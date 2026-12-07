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
	adapterLayerRoot  = regexp.MustCompile(`^((?:model\.)?layers\.\d+\.)`)
)

// comfyNAR 是 ComfyUI 原生 YuE2 的音色阶段前缀：ComfyUI 把作曲阶段放在 text_encoders 下、音色阶段放在 diffusion_model 下，
// 音色阶段沿用作曲阶段的模块名（没有 nar_）。ai-toolkit 等训练出的 YuE2 LoRA 多是这种两阶段合一的文件。
const comfyNAR = "diffusion_model."

// conceptPrefix 是 conceptmod 格式（如 ntc-ai 的 YuE2 滑杆）的前缀：模块路径用短横线连接，
// 如 adapters.model-layers-0-self_attn-k_proj.lora_down.weight，换成点号就是内核认得的名字。
const conceptPrefix = "adapters."

// lowerFactors 是小写的 LoRA 因子后缀到内核写法的对照。
var lowerFactors = map[string]string{".lora_a": ".lora_A", ".lora_b": ".lora_B"}

// adapterTensorName 返回张量所属的阶段，以及写给内核时要用的名字（不用改名时为空串）。
// ComfyUI 音色阶段的名字改成内核的 nar_ 写法，conceptmod 的短横线路径改成点号；内核绑定不上的返回空阶段。
func adapterTensorName(name string) (string, string) {
	// 有的训练脚本把因子写成小写的 lora_a / lora_b（如 stevensu 的纯音乐 KTO 包），内核只认大写。
	for lower, upper := range lowerFactors {
		if base, ok := strings.CutSuffix(name, lower); ok {
			part, rename := adapterTensorName(base + upper)
			if part != "" && rename == "" {
				rename = base + upper
			}
			return part, rename
		}
	}
	if rest, ok := strings.CutPrefix(name, conceptPrefix); ok {
		target, suffix, found := strings.Cut(rest, ".")
		if found && strings.Contains(target, "-") {
			renamed := strings.ReplaceAll(target, "-", ".") + "." + suffix
			if part := adapterTensorPart(renamed); part != "" {
				return part, renamed
			}
		}
		return "", ""
	}
	rest, ok := strings.CutPrefix(name, comfyNAR)
	if !ok {
		return adapterTensorPart(name), ""
	}
	switch adapterTensorPart(rest) {
	case "ar":
		if adapterLayerRoot.MatchString(rest) {
			return "nar", adapterLayerRoot.ReplaceAllString(rest, "${1}nar_")
		}
	case "nar":
		// 只有 vae2llm / llm2vae 本来就属于音色阶段；已带 nar_ 的说明不是 ComfyUI 的写法。
		if !strings.Contains(rest, "nar_") {
			return "nar", rest
		}
	}
	return "", ""
}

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

// AdapterFile 是读过文件头的 safetensors LoRA，每个张量都归到 ar 或 nar。
// 一些社区 LoRA 把两个阶段装在一个文件里；内核每个槽只认自己阶段的名字，遇到别的名字直接拒绝，
// 所以这种文件要按阶段拆成两个文件分别挂（WritePart）。
type AdapterFile struct {
	// Parts 是阶段到张量名（按名字排序）的映射，只含文件里有的阶段。
	Parts    map[string][]string
	tensors  map[string]adapterTensor
	renames  map[string]string
	metadata json.RawMessage
	data     int64
}

type adapterTensor struct {
	Dtype   string   `json:"dtype"`
	Shape   []int64  `json:"shape"`
	Offsets [2]int64 `json:"data_offsets"`
}

// ReadAdapter 读 safetensors 文件头并按阶段归类张量。内核认不出的张量返回 ErrAdapterUnsupported（带第一个认不出的名字）。
func ReadAdapter(r io.ReaderAt, size int64) (*AdapterFile, error) {
	var head [8]byte
	if _, e := r.ReadAt(head[:], 0); e != nil {
		return nil, msg.Err(msg.ErrAdapterInvalid, nil)
	}
	n := binary.LittleEndian.Uint64(head[:])
	if n < 2 || n > 100<<20 || int64(n)+8 > size {
		return nil, msg.Err(msg.ErrAdapterInvalid, nil)
	}
	b := make([]byte, n)
	if _, e := r.ReadAt(b, 8); e != nil {
		return nil, msg.Err(msg.ErrAdapterInvalid, nil)
	}
	var header map[string]json.RawMessage
	if json.Unmarshal(b, &header) != nil {
		return nil, msg.Err(msg.ErrAdapterInvalid, nil)
	}
	f := &AdapterFile{Parts: map[string][]string{}, tensors: make(map[string]adapterTensor, len(header)), metadata: header["__metadata__"], data: 8 + int64(n), renames: map[string]string{}}
	names := make([]string, 0, len(header))
	for name, raw := range header {
		if name == "__metadata__" {
			continue
		}
		var t adapterTensor
		if json.Unmarshal(raw, &t) != nil || t.Offsets[0] < 0 || t.Offsets[1] < t.Offsets[0] || f.data+t.Offsets[1] > size {
			return nil, msg.Err(msg.ErrAdapterInvalid, nil)
		}
		f.tensors[name] = t
		names = append(names, name)
	}
	if len(names) == 0 {
		return nil, msg.Err(msg.ErrAdapterInvalid, nil)
	}
	slices.Sort(names)
	for _, name := range names {
		p, rename := adapterTensorName(name)
		if p == "" {
			return nil, msg.Err(msg.ErrAdapterUnsupported, msg.Params{"detail": name})
		}
		if rename != "" {
			f.renames[name] = rename
		}
		f.Parts[p] = append(f.Parts[p], name)
	}
	return f, nil
}

// Verbatim 表示文件可以原样交给内核：只有一个阶段，名字也不用改。
func (f *AdapterFile) Verbatim() bool { return len(f.Parts) == 1 && len(f.renames) == 0 }

// AdapterPart 读 safetensors 文件头，判断这个 LoRA 挂在哪个阶段：ar 作曲或 nar 音色；两阶段混在一个文件里返回 ErrAdapterMixed。
func AdapterPart(r io.ReaderAt, size int64) (string, error) {
	f, e := ReadAdapter(r, size)
	if e != nil {
		return "", e
	}
	if len(f.Parts) > 1 {
		return "", msg.Err(msg.ErrAdapterMixed, nil)
	}
	for part := range f.Parts {
		return part, nil
	}
	return "", msg.Err(msg.ErrAdapterInvalid, nil)
}

// WritePart 把一个阶段的张量写成独立的 safetensors：文件头只留这些张量（ComfyUI 的音色名改成内核写法）和原来的元数据，
// 数据按原顺序紧排，内容不变。
func (f *AdapterFile) WritePart(w io.Writer, r io.ReaderAt, part string) error {
	names := slices.Clone(f.Parts[part])
	if len(names) == 0 {
		return msg.Err(msg.ErrAdapterInvalid, nil)
	}
	slices.SortFunc(names, func(a, b string) int { return int(f.tensors[a].Offsets[0] - f.tensors[b].Offsets[0]) })
	header := make(map[string]any, len(names)+1)
	if f.metadata != nil {
		header["__metadata__"] = f.metadata
	}
	offset := int64(0)
	for _, name := range names {
		t := f.tensors[name]
		length := t.Offsets[1] - t.Offsets[0]
		written := name
		if rename, ok := f.renames[name]; ok {
			written = rename
		}
		header[written] = adapterTensor{Dtype: t.Dtype, Shape: t.Shape, Offsets: [2]int64{offset, offset + length}}
		offset += length
	}
	b, e := json.Marshal(header)
	if e != nil {
		return e
	}
	// 文件头按 8 字节对齐，用空格补齐（safetensors 的惯例）。
	for len(b)%8 != 0 {
		b = append(b, ' ')
	}
	if _, e = w.Write(append(binary.LittleEndian.AppendUint64(nil, uint64(len(b))), b...)); e != nil {
		return e
	}
	for _, name := range names {
		t := f.tensors[name]
		if _, e = io.Copy(w, io.NewSectionReader(r, f.data+t.Offsets[0], t.Offsets[1]-t.Offsets[0])); e != nil {
			return e
		}
	}
	return nil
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
