package catalog

import (
	_ "embed"
	"encoding/json"
	"yovoice/internal/msg"
)

// yue2_styles.json 是 YuE2 风格包的唯一来源：每个包是一到两个实测能在当前内核加载的 LoRA 文件，
// 固定仓库版本与校验值；界面经 Vite 别名直接读同一文件，按包 ID 取说明。
//
//go:embed yue2_styles.json
var stylesJSON []byte

// StylePackFile 是风格包里的一个 LoRA 文件，Part 是它挂的阶段：ar 作曲、nar 音色。
type StylePackFile struct {
	Part     string  `json:"part"`
	Repo     string  `json:"repo"`
	Revision string  `json:"revision"`
	Path     string  `json:"path"`
	Size     int64   `json:"size"`
	SHA256   string  `json:"sha256"`
	Scale    float64 `json:"scale"`
}

// StylePack 是一组一起用的 LoRA。Lyrics 不为空时是这个包训练时用的段落骨架，歌词为空时填进去。
type StylePack struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Author  string          `json:"author"`
	License string          `json:"license"`
	Link    string          `json:"link"`
	Lyrics  string          `json:"lyrics,omitempty"`
	Files   []StylePackFile `json:"files"`
}

// StylePacks 是全部风格包，按目录顺序。
var StylePacks []StylePack

func init() {
	var styles struct {
		Packs []StylePack `json:"packs"`
	}
	if e := json.Unmarshal(stylesJSON, &styles); e != nil {
		panic(e)
	}
	StylePacks = styles.Packs
}

// LookupStylePack 按 ID 找风格包。
func LookupStylePack(id string) (StylePack, error) {
	for _, p := range StylePacks {
		if p.ID == id {
			return p, nil
		}
	}
	return StylePack{}, msg.Err(msg.ErrRequestInvalid, nil)
}

// Size 是包里全部文件的大小。
func (p StylePack) Size() int64 {
	var n int64
	for _, f := range p.Files {
		n += f.Size
	}
	return n
}

// URL 返回文件的下载地址；风格包只在 Hugging Face，选 ModelScope 时改用 hf-mirror。
func (f StylePackFile) URL(source string) (string, error) {
	return ModelPackage{Repo: f.Repo, Revision: f.Revision}.FileURL(source, f.Path)
}
