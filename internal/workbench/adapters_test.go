package workbench

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"yovoice/internal/catalog"
	"yovoice/internal/engine"
	"yovoice/internal/msg"
	"yovoice/internal/schema"
)

const (
	arHeader  = `{"__metadata__":{},"layers.0.self_attn.q_proj.lora_A":{"dtype":"BF16","shape":[1],"data_offsets":[0,2]}}`
	narHeader = `{"layers.0.nar_mlp.down_proj.lora_A":{"dtype":"BF16","shape":[1],"data_offsets":[0,2]}}`
)

func writeSafetensors(t *testing.T, path string, header string) {
	t.Helper()
	b := binary.LittleEndian.AppendUint64(nil, uint64(len(header)))
	b = append(append(b, header...), make([]byte, 16)...)
	must(t, os.WriteFile(path, b, 0600))
}

// 导入的 LoRA 复制进数据目录，按 ID 列出与删除；不是 safetensors 的文件不落盘。
func TestImportAdapter(t *testing.T) {
	w, err := New(t.TempDir())
	must(t, err)
	defer w.Close()
	dir := t.TempDir()
	good := filepath.Join(dir, "city pop.safetensors")
	writeSafetensors(t, good, arHeader)
	imported, err := w.ImportAdapter(good)
	must(t, err)
	if len(imported) != 1 || imported[0].Name != "city pop" || imported[0].Size == 0 || imported[0].Part != "ar" {
		t.Fatalf("适配器信息不对：%+v", imported)
	}
	a := imported[0]
	list, err := w.ListAdapters()
	must(t, err)
	if len(list) != 1 || list[0].ID != a.ID {
		t.Fatalf("列表应只有刚导入的适配器：%+v", list)
	}
	bad := filepath.Join(dir, "bad.safetensors")
	must(t, os.WriteFile(bad, []byte("not a tensor file at all"), 0600))
	if _, err = w.ImportAdapter(bad); !isCode(err, msg.ErrAdapterInvalid) {
		t.Fatalf("坏文件应被拒绝：%v", err)
	}
	truncated := filepath.Join(dir, "short.safetensors")
	must(t, os.WriteFile(truncated, binary.LittleEndian.AppendUint64(nil, 1<<20), 0600))
	if _, err = w.ImportAdapter(truncated); !isCode(err, msg.ErrAdapterInvalid) {
		t.Fatalf("头长度超出文件的应被拒绝：%v", err)
	}
	if _, err = w.ImportAdapter("relative.safetensors"); !isCode(err, msg.ErrAdapterInvalid) {
		t.Fatalf("相对路径应被拒绝：%v", err)
	}
	// 内核认不出的格式在导入时就拒绝，并说明原因。
	comfy := filepath.Join(dir, "comfy.safetensors")
	writeSafetensors(t, comfy, `{"diffusion_model.transformer_blocks.0.attn.to_q.lora_A.weight":{"dtype":"BF16","shape":[1],"data_offsets":[0,2]}}`)
	if _, err = w.ImportAdapter(comfy); !isCode(err, msg.ErrAdapterUnsupported) {
		t.Fatalf("别的模型的 LoRA 应被拒绝：%v", err)
	}
	// 两阶段混装的文件拆成作曲、音色两个同名适配器，各自只含本阶段的张量。
	mixed := filepath.Join(dir, "mixed.safetensors")
	writeSafetensors(t, mixed, `{"__metadata__":{"rank":"8"},"layers.0.mlp.up_proj.lora_A":{"dtype":"BF16","shape":[1],"data_offsets":[0,2]},"layers.0.nar_mlp.up_proj.lora_A":{"dtype":"BF16","shape":[1],"data_offsets":[2,4]}}`)
	split, err := w.ImportAdapter(mixed)
	must(t, err)
	if len(split) != 2 || split[0].Part != "ar" || split[1].Part != "nar" || split[0].Name != "mixed" || split[1].Name != "mixed" {
		t.Fatalf("混装文件应拆成两个阶段：%+v", split)
	}
	for _, a := range split {
		path := filepath.Join(engine.AdapterDir(w.Store.Root), a.ID+".safetensors")
		f, err := os.Open(path)
		must(t, err)
		info, _ := f.Stat()
		part, err := engine.AdapterPart(f, info.Size())
		f.Close()
		if err != nil || part != a.Part || info.Size() != a.Size {
			t.Fatalf("拆出的 %s 文件不对：%q %v", a.Part, part, err)
		}
		must(t, w.DeleteAdapter(a.ID))
	}
	other := filepath.Join(dir, "model.gguf")
	writeSafetensors(t, other, `{}`)
	if _, err = w.ImportAdapter(other); !isCode(err, msg.ErrAdapterInvalid) {
		t.Fatalf("扩展名不对的应被拒绝：%v", err)
	}
	must(t, w.DeleteAdapter(a.ID))
	list, err = w.ListAdapters()
	must(t, err)
	if len(list) != 0 {
		t.Fatalf("删除后列表应为空：%+v", list)
	}
	if err = w.DeleteAdapter("../x"); err == nil {
		t.Fatal("无效 ID 应被拒绝")
	}
}

// 旧版导入的适配器没有记阶段：列出时补读文件头并写回，认不出的不再列出。
func TestListAdaptersBackfillsPart(t *testing.T) {
	w, err := New(t.TempDir())
	must(t, err)
	defer w.Close()
	dir := engine.AdapterDir(w.Store.Root)
	must(t, os.MkdirAll(dir, 0700))
	legacy := func(header string) string {
		a := Adapter{ID: schema.NewID(), Name: "old"}
		writeSafetensors(t, filepath.Join(dir, a.ID+".safetensors"), header)
		must(t, saveAdapter(dir, a))
		return a.ID
	}
	nar := legacy(narHeader)
	legacy(`{"hum_proj.0.weight":{"dtype":"BF16","shape":[1],"data_offsets":[0,2]}}`)
	list, err := w.ListAdapters()
	must(t, err)
	if len(list) != 1 || list[0].ID != nar || list[0].Part != "nar" {
		t.Fatalf("应只列出补上阶段的音色适配器：%+v", list)
	}
	b, err := os.ReadFile(filepath.Join(dir, nar+".json"))
	must(t, err)
	if !strings.Contains(string(b), `"part":"nar"`) {
		t.Fatalf("阶段应写回说明文件：%s", b)
	}
}

// 风格包按文件下载、校验后登记成带包 ID 与阶段的适配器；已下好的阶段不再下载，阶段与目录不符的文件不登记。
func TestDownloadStylePack(t *testing.T) {
	w, err := New(t.TempDir())
	must(t, err)
	defer w.Close()
	tensors := func(header string) []byte {
		b := binary.LittleEndian.AppendUint64(nil, uint64(len(header)))
		return append(append(b, header...), 0, 0)
	}
	ar, nar := tensors(arHeader), tensors(narHeader)
	both := tensors(`{"text_encoders.model.layers.0.mlp.up_proj.lora_A.weight":{"dtype":"BF16","shape":[1],"data_offsets":[0,1]},"diffusion_model.model.layers.0.mlp.up_proj.lora_A.weight":{"dtype":"BF16","shape":[1],"data_offsets":[1,2]}}`)
	file := func(part, path string, content []byte) catalog.StylePackFile {
		return catalog.StylePackFile{Part: part, Repo: "test/pack", Revision: "rev", Path: path, Size: int64(len(content)), SHA256: fmt.Sprintf("%x", sha256.Sum256(content)), Scale: 1}
	}
	requests := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(func(out http.ResponseWriter, req *http.Request) {
		requests[filepath.Base(req.URL.Path)]++
		switch filepath.Base(req.URL.Path) {
		case "ar.safetensors":
			_, _ = out.Write(ar)
		case "nar.safetensors", "wrong.safetensors":
			_, _ = out.Write(nar)
		case "both.safetensors":
			_, _ = out.Write(both)
		default:
			http.NotFound(out, req)
		}
	}))
	defer server.Close()
	useModelTestServer(t, w, server)
	pack := catalog.StylePack{ID: "test-pack", Name: "Test Pack", Files: []catalog.StylePackFile{file("ar", "ar.safetensors", ar), file("nar", "nar.safetensors", nar)}}
	must(t, w.downloadStylePack(context.Background(), pack, "huggingface"))
	must(t, w.downloadStylePack(context.Background(), pack, "huggingface"))
	list, err := w.ListAdapters()
	must(t, err)
	parts := map[string]bool{}
	for _, a := range list {
		if a.Pack != "test-pack" || a.Name != "Test Pack" {
			t.Fatalf("包信息不对：%+v", a)
		}
		parts[a.Part] = true
	}
	if len(list) != 2 || !parts["ar"] || !parts["nar"] || requests["ar.safetensors"] != 1 || requests["nar.safetensors"] != 1 {
		t.Fatalf("应各下载一次并登记两个阶段：%+v %v", list, requests)
	}
	wrong := catalog.StylePack{ID: "wrong", Name: "Wrong", Files: []catalog.StylePackFile{file("ar", "wrong.safetensors", nar)}}
	if err = w.downloadStylePack(context.Background(), wrong, "huggingface"); !isCode(err, msg.ErrAdapterWrongPart) {
		t.Fatalf("阶段与目录不符应报错：%v", err)
	}
	if list, _ = w.ListAdapters(); len(list) != 2 {
		t.Fatalf("不符的文件不应登记：%+v", list)
	}
	// 两阶段合一的文件按阶段各列一次：只下载一次，拆成两个适配器，临时文件删掉。
	mixed := catalog.StylePack{ID: "mixed", Name: "Mixed", Files: []catalog.StylePackFile{file("ar", "both.safetensors", both), file("nar", "both.safetensors", both)}}
	if mixed.Size() != int64(len(both)) {
		t.Fatalf("同一文件只应算一次大小：%d", mixed.Size())
	}
	must(t, w.downloadStylePack(context.Background(), mixed, "huggingface"))
	list, _ = w.ListAdapters()
	mixedParts := map[string]bool{}
	for _, a := range list {
		if a.Pack == "mixed" {
			mixedParts[a.Part] = true
		}
	}
	leftovers, _ := filepath.Glob(filepath.Join(engine.AdapterDir(w.Store.Root), ".pack-*"))
	if !mixedParts["ar"] || !mixedParts["nar"] || requests["both.safetensors"] != 1 || len(leftovers) != 0 {
		t.Fatalf("合一文件应下载一次拆成两个阶段：%v %v %v", mixedParts, requests, leftovers)
	}
	if err = w.DownloadStylePack("missing"); err == nil {
		t.Fatal("不存在的风格包应报错")
	}
}
