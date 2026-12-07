package engine

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"yovoice/internal/catalog"
	"yovoice/internal/msg"
	"yovoice/internal/schema"
)

// 作品选的 LoRA 换成 YuE2 的会话参数；文件被删时报适配器缺失，其他模型不受影响。
func TestWithAdapters(t *testing.T) {
	root := t.TempDir()
	id := schema.NewID()
	if err := os.MkdirAll(AdapterDir(root), 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(AdapterDir(root), id+".safetensors")
	if err := os.WriteFile(path, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	base := catalog.ModelPackage{Family: "yue2", SessionOptions: map[string]string{"yue2.keep": "1"}}
	d := schema.Draft{SynthesisSettings: schema.SynthesisSettings{ModelOptions: map[string]map[string]any{"yue2": {"nar_lora": id, "nar_lora_scale": 0.5, "ar_lora": ""}}}}
	got, err := withAdapters(root, d, base)
	if err != nil {
		t.Fatal(err)
	}
	if got.SessionOptions["yue2.nar_lora"] != path || got.SessionOptions["yue2.nar_lora_scale"] != "0.5" || got.SessionOptions["yue2.keep"] != "1" {
		t.Fatalf("会话参数不对：%v", got.SessionOptions)
	}
	if _, ok := got.SessionOptions["yue2.ar_lora"]; ok || len(base.SessionOptions) != 1 {
		t.Fatalf("未选的部分不应传，原定义不应被改：%v %v", got.SessionOptions, base.SessionOptions)
	}
	other, err := withAdapters(root, d, catalog.ModelPackage{Family: "ace_step"})
	if err != nil || other.SessionOptions != nil {
		t.Fatalf("非 YuE2 模型不应带 LoRA：%v %v", other.SessionOptions, err)
	}
	// 导入时记成作曲的文件放进音色槽，生成前就拦下。
	if err = os.WriteFile(filepath.Join(AdapterDir(root), id+".json"), []byte(`{"id":"`+id+`","part":"ar"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = withAdapters(root, d, base); err == nil || err.(*msg.CallError).Code != msg.ErrAdapterWrongPart {
		t.Fatalf("放错阶段应报 ErrAdapterWrongPart：%v", err)
	}
	if err = os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err = withAdapters(root, d, base); err == nil || err.(*msg.CallError).Code != msg.ErrAdapterMissing {
		t.Fatalf("文件被删时应报适配器缺失：%v", err)
	}
}

// safetensorsHeader 生成只有文件头的 safetensors，张量数据不参与识别。
func safetensorsHeader(t *testing.T, names ...string) *bytes.Reader {
	t.Helper()
	header := map[string]any{"__metadata__": map[string]string{"rank": "32"}}
	for _, name := range names {
		header[name] = map[string]any{"dtype": "BF16", "shape": []int{1}, "data_offsets": []int{0, 2}}
	}
	b, err := json.Marshal(header)
	if err != nil {
		t.Fatal(err)
	}
	out := binary.LittleEndian.AppendUint64(nil, uint64(len(b)))
	return bytes.NewReader(append(append(out, b...), 0, 0))
}

// 识别规则与内核的绑定一致：原生、PEFT、kohya、ComfyUI 下划线写法都按层投影归到作曲或音色，
// vae2llm / llm2vae 的替换与 LoRA 归到音色；ComfyUI 的 diffusion_model 前缀、两阶段混装、越界层号都拒绝。
func TestAdapterPart(t *testing.T) {
	cases := []struct {
		names []string
		part  string
		code  msg.Code
	}{
		{[]string{"layers.0.self_attn.q_proj.lora_A", "layers.0.self_attn.q_proj.lora_B", "layers.27.mlp.down_proj.lora_A"}, "ar", ""},
		{[]string{"base_model.model.model.layers.3.mlp.gate_proj.lora_A.weight", "base_model.model.model.layers.3.mlp.gate_proj.lora_B.weight"}, "ar", ""},
		{[]string{"text_encoders.model.layers.1.self_attn.qkv_proj.lora_down.weight", "text_encoders.model.layers.1.self_attn.qkv_proj.lora_up.weight", "text_encoders.model.layers.1.self_attn.qkv_proj.alpha"}, "ar", ""},
		{[]string{"lora_unet_layers_2_mlp_gate_up_proj.lora_down.weight", "lora_unet_layers_2_mlp_gate_up_proj.lora_up.weight"}, "ar", ""},
		{[]string{"model.layers.0.nar_mlp.down_proj.lora_A", "llm2vae.lora_A", "llm2vae.lora_B"}, "nar", ""},
		{[]string{"layers.5.nar_self_attn.o_proj.lokr_w1", "layers.5.nar_self_attn.o_proj.lokr_w2", "vae2llm.weight", "vae2llm.bias"}, "nar", ""},
		{[]string{"diffusion_model.model.layers.0.mlp.down_proj.lora_down.weight"}, "", msg.ErrAdapterUnsupported},
		{[]string{"layers.0.mlp.down_proj.lora_a"}, "", msg.ErrAdapterUnsupported},
		{[]string{"layers.28.mlp.down_proj.lora_A"}, "", msg.ErrAdapterUnsupported},
		{[]string{"hum_proj.0.weight"}, "", msg.ErrAdapterUnsupported},
		{[]string{"layers.0.self_attn.q_proj.bias"}, "", msg.ErrAdapterUnsupported},
		{[]string{"layers.0.mlp.up_proj.lora_A", "layers.0.nar_mlp.up_proj.lora_A"}, "", msg.ErrAdapterMixed},
		{nil, "", msg.ErrAdapterInvalid},
	}
	for _, c := range cases {
		r := safetensorsHeader(t, c.names...)
		part, err := AdapterPart(r, r.Size())
		code := msg.Code("")
		if err != nil {
			code = err.(*msg.CallError).Code
		}
		if part != c.part || code != c.code {
			t.Errorf("%v: 得到 %q %v，应为 %q %q", c.names, part, err, c.part, c.code)
		}
	}
	if _, err := AdapterPart(bytes.NewReader([]byte("not a safetensors")), 17); err == nil {
		t.Error("不是 safetensors 应报错")
	}
	r := safetensorsHeader(t, "diffusion_model.model.layers.0.mlp.down_proj.lora_up.weight")
	if _, err := AdapterPart(r, r.Size()); err.(*msg.CallError).Params["detail"] != "diffusion_model.model.layers.0.mlp.down_proj.lora_up.weight" {
		t.Errorf("认不出时应带上张量名：%v", err)
	}
}
