package engine

import (
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"yovoice/internal/catalog"
	"yovoice/internal/msg"
	"yovoice/internal/schema"
)

// AdapterDir 是导入的 LoRA 适配器所在目录：每个适配器存成 <ID>.safetensors，名称等信息在同名 .json 里。
func AdapterDir(root string) string { return filepath.Join(root, "adapters") }

// AdapterParts 是 YuE2 可挂 LoRA 的两半：ar 写谱与演唱（作曲），nar 声学解码（音色）。
var AdapterParts = []string{"ar", "nar"}

// adapterKeys 是 YuE2 生成参数里的 LoRA 选项：在启动内核时作为会话参数传入，不放进请求。
var adapterKeys = []string{"ar_lora", "ar_lora_scale", "nar_lora", "nar_lora_scale"}

// adapterLayers 是 YuE2-3B 的层数。下面的识别规则照内核 yue2/lora.cpp 的绑定与 weight_adapter.cpp 的命名：
// 去掉固定前缀和因子后缀后，名字必须落在某一层的投影上（带 nar_ 的是音色阶段），或是音色阶段的 vae2llm / llm2vae。
const adapterLayers = 28

var (
	adapterPrefixes = []string{"base_model.model.", "text_encoders.", "lora_unet_", "lora_transformer_", "lycoris_"}
	adapterFactors  = []string{".lora_A.weight", ".lora_B.weight", ".lora_A.default.weight", ".lora_B.default.weight", ".lora_A", ".lora_B",
		".lora_down.weight", ".lora_up.weight", ".lokr_w1", ".lokr_w2", ".lokr_w1_a", ".lokr_w1_b", ".lokr_w2_a", ".lokr_w2_b", ".alpha"}
	adapterDotted     = regexp.MustCompile(`^(?:model\.)?layers\.(\d+)\.(nar_)?(?:self_attn\.(?:q|k|v|o|qkv)_proj|mlp\.(?:gate|up|down|gate_up)_proj)$`)
	adapterUnderscore = regexp.MustCompile(`^(?:model_)?layers_(\d+)_(nar_)?(?:self_attn_(?:q|k|v|o|qkv)_proj|mlp_(?:gate|up|down|gate_up)_proj)$`)
	adapterBridge     = regexp.MustCompile(`^(?:vae2llm|llm2vae)$`)
)

// adapterTarget 返回去掉前缀与后缀后的目标名所属的阶段，内核没有绑定的返回空串。
func adapterTarget(target string) string {
	if adapterBridge.MatchString(target) {
		return "nar"
	}
	m := adapterDotted.FindStringSubmatch(target)
	if m == nil {
		m = adapterUnderscore.FindStringSubmatch(target)
	}
	if m == nil {
		return ""
	}
	if layer, e := strconv.Atoi(m[1]); e != nil || layer >= adapterLayers {
		return ""
	}
	if m[2] != "" {
		return "nar"
	}
	return "ar"
}

// adapterTensorPart 返回一个张量所属的阶段（ar / nar），内核绑定不上的返回空串。
func adapterTensorPart(name string) string {
	strip := func(n string) string {
		for _, prefix := range adapterPrefixes {
			if rest, ok := strings.CutPrefix(n, prefix); ok {
				return rest
			}
		}
		return n
	}
	for _, suffix := range adapterFactors {
		if target, ok := strings.CutSuffix(name, suffix); ok {
			return adapterTarget(strings.TrimSuffix(strip(target), ".weight"))
		}
	}
	// 不是 LoRA 因子的张量是整体替换的权重；偏置只有 vae2llm / llm2vae 有。
	if target, ok := strings.CutSuffix(strip(name), ".weight"); ok {
		return adapterTarget(target)
	}
	if target, ok := strings.CutSuffix(strip(name), ".bias"); ok && adapterBridge.MatchString(target) {
		return "nar"
	}
	return ""
}

// AdapterPart 读 safetensors 文件头，判断这个 LoRA 挂在哪个阶段：ar 作曲或 nar 音色。
// 内核认不出的张量返回 ErrAdapterUnsupported（带第一个认不出的名字），两阶段混在一个文件里返回 ErrAdapterMixed。
func AdapterPart(r io.ReaderAt, size int64) (string, error) {
	var head [8]byte
	if _, e := r.ReadAt(head[:], 0); e != nil {
		return "", msg.Err(msg.ErrAdapterInvalid, nil)
	}
	n := binary.LittleEndian.Uint64(head[:])
	if n < 2 || n > 100<<20 || int64(n)+8 > size {
		return "", msg.Err(msg.ErrAdapterInvalid, nil)
	}
	b := make([]byte, n)
	if _, e := r.ReadAt(b, 8); e != nil {
		return "", msg.Err(msg.ErrAdapterInvalid, nil)
	}
	var header map[string]json.RawMessage
	if json.Unmarshal(b, &header) != nil {
		return "", msg.Err(msg.ErrAdapterInvalid, nil)
	}
	names := make([]string, 0, len(header))
	for name := range header {
		if name != "__metadata__" {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return "", msg.Err(msg.ErrAdapterInvalid, nil)
	}
	slices.Sort(names)
	part := ""
	for _, name := range names {
		p := adapterTensorPart(name)
		if p == "" {
			return "", msg.Err(msg.ErrAdapterUnsupported, msg.Params{"detail": name})
		}
		if part != "" && p != part {
			return "", msg.Err(msg.ErrAdapterMixed, nil)
		}
		part = p
	}
	return part, nil
}

// adapterPartOf 读导入时记下的阶段；旧版导入的没有记录，返回空串不检查。
func adapterPartOf(root, id string) string {
	b, e := os.ReadFile(filepath.Join(AdapterDir(root), id+".json"))
	if e != nil {
		return ""
	}
	var a struct {
		Part string `json:"part"`
	}
	_ = json.Unmarshal(b, &a)
	return a.Part
}

// withAdapters 把作品选的 LoRA 换成会话参数 yue2.<ar|nar>_lora 与强度；换了 LoRA 或强度时内核按新参数重启。
func withAdapters(root string, d schema.Draft, definition catalog.ModelPackage) (catalog.ModelPackage, error) {
	if definition.Family != "yue2" {
		return definition, nil
	}
	options := d.ModelOptions["yue2"]
	var session map[string]string
	for _, part := range AdapterParts {
		id, _ := options[part+"_lora"].(string)
		if id == "" {
			continue
		}
		if !schema.ValidID(id) {
			return definition, msg.Err(msg.ErrParamsOutOfRange, nil)
		}
		path := filepath.Join(AdapterDir(root), id+".safetensors")
		if _, err := os.Stat(path); err != nil {
			return definition, msg.Err(msg.ErrAdapterMissing, nil)
		}
		// 作曲的文件放进音色槽（或反过来）内核会拒绝加载，这里先给出能看懂的原因。
		if p := adapterPartOf(root, id); p != "" && p != part {
			return definition, msg.Err(msg.ErrAdapterWrongPart, nil)
		}
		if session == nil {
			session = make(map[string]string, len(definition.SessionOptions)+4)
			for key, value := range definition.SessionOptions {
				session[key] = value
			}
		}
		scale := 1.0
		if value, ok := options[part+"_lora_scale"].(float64); ok {
			scale = value
		}
		session["yue2."+part+"_lora"] = path
		session["yue2."+part+"_lora_scale"] = strconv.FormatFloat(scale, 'g', -1, 64)
	}
	if session != nil {
		definition.SessionOptions = session
	}
	return definition, nil
}
