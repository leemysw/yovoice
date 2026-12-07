package workbench

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"yovoice/internal/catalog"
	"yovoice/internal/diag"
	"yovoice/internal/download"
	"yovoice/internal/engine"
	"yovoice/internal/msg"
	"yovoice/internal/platform"
	"yovoice/internal/schema"
)

// Adapter 是导入的一个 YuE2 LoRA（或 LoKr）适配器。文件复制进数据目录，作品按 ID 引用，
// 换电脑或移走原文件都不影响已有作品。Part 是它挂的阶段（ar 作曲、nar 音色），导入时读文件头判断；
// Pack 是从风格包下载时的包 ID。
type Adapter struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Size      int64     `json:"size"`
	Part      string    `json:"part"`
	Pack      string    `json:"pack,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// adapterLimit 是单个适配器文件的上限；YuE2 的 LoRA 通常几十到几百 MB。
const adapterLimit = 4 << 30

// ListAdapters 列出已导入的适配器，新导入的在前。
func (w *Workbench) ListAdapters() ([]Adapter, error) {
	dir := engine.AdapterDir(w.Store.Root)
	entries, e := os.ReadDir(dir)
	if os.IsNotExist(e) {
		return []Adapter{}, nil
	}
	if e != nil {
		return nil, e
	}
	list := []Adapter{}
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok || !schema.ValidID(id) {
			continue
		}
		b, e := os.ReadFile(filepath.Join(dir, entry.Name()))
		var a Adapter
		if e != nil || json.Unmarshal(b, &a) != nil || a.ID != id {
			continue
		}
		if a.Part == "" {
			// 旧版导入时没有记阶段，补读一次文件头；认不出的不再列出，免得选了才在生成时报错。
			if a.Part = adapterFilePart(filepath.Join(dir, id+".safetensors")); a.Part == "" {
				continue
			}
			if b, e := json.Marshal(a); e == nil {
				_ = platform.WriteFileAtomic(filepath.Join(dir, id+".json"), b, 0600)
			}
		} else if _, e := os.Stat(filepath.Join(dir, id+".safetensors")); e != nil {
			continue
		}
		list = append(list, a)
	}
	slices.SortFunc(list, func(a, b Adapter) int { return b.CreatedAt.Compare(a.CreatedAt) })
	return list, nil
}

// ImportAdapter 读文件头判断阶段后把适配器复制进数据目录，名称取原文件名。
// 内核认不出的格式（如 ComfyUI 专用的 diffusion_model 前缀）和两阶段混装的文件在这里就拒绝。
func (w *Workbench) ImportAdapter(path string) (Adapter, error) {
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), ".safetensors") {
		return Adapter{}, msg.Err(msg.ErrAdapterInvalid, nil)
	}
	f, e := os.Open(path)
	if e != nil {
		return Adapter{}, msg.Err(msg.ErrAudioPathInvalid, nil)
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil || !info.Mode().IsRegular() || info.Size() > adapterLimit {
		return Adapter{}, msg.Err(msg.ErrAdapterInvalid, nil)
	}
	part, e := engine.AdapterPart(f, info.Size())
	if e != nil {
		return Adapter{}, e
	}
	dir := engine.AdapterDir(w.Store.Root)
	if e = os.MkdirAll(dir, 0700); e != nil {
		return Adapter{}, e
	}
	a := Adapter{ID: schema.NewID(), Name: strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)), Size: info.Size(), Part: part, CreatedAt: time.Now().UTC()}
	if schema.TextLen(a.Name) > 120 {
		a.Name = string([]rune(a.Name)[:120])
	}
	dest := filepath.Join(dir, a.ID+".safetensors")
	out, e := os.OpenFile(dest+".part", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return Adapter{}, e
	}
	_, e = io.Copy(out, io.NewSectionReader(f, 0, info.Size()))
	if c := out.Close(); e == nil {
		e = c
	}
	if e == nil {
		e = os.Rename(dest+".part", dest)
	}
	if e != nil {
		_ = os.Remove(dest + ".part")
		return Adapter{}, e
	}
	if e = saveAdapter(dir, a); e != nil {
		_ = os.Remove(dest)
		return Adapter{}, e
	}
	diag.Log(w.Store.Root, "adapter.imported", "adapter_id", a.ID, "size", a.Size, "part", a.Part)
	return a, nil
}

// saveAdapter 写适配器的说明文件；文件本身已在 <ID>.safetensors。
func saveAdapter(dir string, a Adapter) error {
	b, _ := json.Marshal(a)
	return platform.WriteFileAtomic(filepath.Join(dir, a.ID+".json"), b, 0600)
}

// adapterFilePart 读已落盘文件的阶段，读不出或认不出时返回空串。
func adapterFilePart(path string) string {
	f, e := os.Open(path)
	if e != nil {
		return ""
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil {
		return ""
	}
	part, _ := engine.AdapterPart(f, info.Size())
	return part
}

// DownloadStylePack 下载风格包里还没有的文件，按包与阶段登记成适配器。它占用模型下载的位置，
// 进度显示在模型活动里；别的模型正在下载时返回忙。中断后再下载从断点续传。
func (w *Workbench) DownloadStylePack(id string) error {
	pack, err := catalog.LookupStylePack(id)
	if err != nil {
		return err
	}
	source := w.Store.Read().Preferences.DownloadSource
	_, err = w.start("download", msg.ActivityDownload, msg.Params{"name": pack.Name}, ptr(pack.ID), func(ctx context.Context) error {
		return w.downloadStylePack(ctx, pack, source)
	})
	return err
}

func (w *Workbench) downloadStylePack(ctx context.Context, pack catalog.StylePack, source string) error {
	dir := engine.AdapterDir(w.Store.Root)
	have, err := w.ListAdapters()
	if err != nil {
		return err
	}
	total, done := pack.Size(), int64(0)
	for _, file := range pack.Files {
		if slices.ContainsFunc(have, func(a Adapter) bool { return a.Pack == pack.ID && a.Part == file.Part }) {
			done += file.Size
			continue
		}
		url, err := file.URL(source)
		if err != nil {
			return err
		}
		// 固定的临时名让中断的下载能续传；校验通过后改名成新的适配器 ID。
		temp := filepath.Join(dir, ".pack-"+pack.ID+"-"+file.Part+".safetensors")
		if err = download.File(ctx, w.client, url, temp, file.SHA256, file.Size, func(received, _ int64) {
			w.progressOf("download", msg.ActivityDownloading, msg.Params{"name": pack.Name}, done+received, total)
		}); err != nil {
			return err
		}
		if part := adapterFilePart(temp); part != file.Part {
			_ = os.Remove(temp)
			return msg.Err(msg.ErrAdapterWrongPart, nil)
		}
		a := Adapter{ID: schema.NewID(), Name: pack.Name, Size: file.Size, Part: file.Part, Pack: pack.ID, CreatedAt: time.Now().UTC()}
		dest := filepath.Join(dir, a.ID+".safetensors")
		if err = os.Rename(temp, dest); err != nil {
			return err
		}
		if err = saveAdapter(dir, a); err != nil {
			_ = os.Remove(dest)
			return err
		}
		done += file.Size
		diag.Log(w.Store.Root, "adapter.downloaded", "adapter_id", a.ID, "pack", pack.ID, "part", a.Part)
	}
	return nil
}

// DeleteAdapter 删除一个适配器；仍在用它的作品生成时会提示适配器已删除。
func (w *Workbench) DeleteAdapter(id string) error {
	if !schema.ValidID(id) {
		return msg.Err(msg.ErrRequestInvalid, nil)
	}
	dir := engine.AdapterDir(w.Store.Root)
	if e := os.Remove(filepath.Join(dir, id+".safetensors")); e != nil && !os.IsNotExist(e) {
		return e
	}
	if e := os.Remove(filepath.Join(dir, id+".json")); e != nil && !os.IsNotExist(e) {
		return e
	}
	return nil
}
