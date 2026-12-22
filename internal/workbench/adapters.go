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
// 两个阶段装在一个文件里的（多是 ComfyUI 格式）按阶段拆成两个适配器（同名，分别出现在作曲和音色列表里），
// 内核每个槽只认自己阶段的张量；ComfyUI 音色阶段的张量名顺便改成内核的写法。
func (w *Workbench) ImportAdapter(path string) ([]Adapter, error) {
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), ".safetensors") {
		return nil, msg.Err(msg.ErrAdapterInvalid, nil)
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, msg.Err(msg.ErrAudioPathInvalid, nil)
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil || !info.Mode().IsRegular() || info.Size() > adapterLimit {
		return nil, msg.Err(msg.ErrAdapterInvalid, nil)
	}
	file, e := engine.ReadAdapter(f, info.Size())
	if e != nil {
		return nil, e
	}
	dir := engine.AdapterDir(w.Store.Root)
	if e = os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if schema.TextLen(name) > 120 {
		name = string([]rune(name)[:120])
	}
	var imported []Adapter
	for _, part := range engine.AdapterParts {
		if len(file.Parts[part]) == 0 {
			continue
		}
		a := Adapter{ID: schema.NewID(), Name: name, Part: part, CreatedAt: time.Now().UTC()}
		dest := filepath.Join(dir, a.ID+".safetensors")
		if file.Verbatim() {
			a.Size, e = copyAdapter(dest, func(out io.Writer) error {
				_, e := io.Copy(out, io.NewSectionReader(f, 0, info.Size()))
				return e
			})
		} else {
			a.Size, e = copyAdapter(dest, func(out io.Writer) error { return file.WritePart(out, f, part) })
		}
		if e == nil {
			if e = saveAdapter(dir, a); e != nil {
				_ = os.Remove(dest)
			}
		}
		if e != nil {
			for _, done := range imported {
				_ = w.DeleteAdapter(done.ID)
			}
			return nil, e
		}
		imported = append(imported, a)
		diag.Log(w.Store.Root, "adapter.imported", "adapter_id", a.ID, "size", a.Size, "part", a.Part, "converted", !file.Verbatim())
	}
	return imported, nil
}

// copyAdapter 经临时文件写出适配器，写完再改名，返回文件大小。
func copyAdapter(dest string, write func(io.Writer) error) (int64, error) {
	out, e := os.OpenFile(dest+".part", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return 0, e
	}
	e = write(out)
	if c := out.Close(); e == nil {
		e = c
	}
	var info os.FileInfo
	if e == nil {
		info, e = os.Stat(dest + ".part")
	}
	if e == nil {
		e = os.Rename(dest+".part", dest)
	}
	if e != nil {
		_ = os.Remove(dest + ".part")
		return 0, e
	}
	return info.Size(), nil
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
// 进度显示在模型活动里；别的模型或风格包正在下载时和模型一样排队，等前面的下完自动开始。中断后再下载从断点续传。
func (w *Workbench) DownloadStylePack(id string) error {
	pack, err := catalog.LookupStylePack(id)
	if err != nil {
		return err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	s := w.Store.Read()
	source := s.Preferences.DownloadSource
	if w.installCancel != nil {
		// 只有别的下载在进行时才能排队；同一个包正在下载，或模型槽被导入等操作占用时仍然拒绝。
		a := s.ModelActivity
		if w.closed || a == nil || a.Kind != "download" || a.ModelID == nil || *a.ModelID == id {
			return msg.Err(msg.ErrBusy, nil)
		}
		if slices.Contains(s.QueuedPacks, id) {
			return nil
		}
		if err = w.Store.Update(func(s *schema.State) { s.QueuedPacks = append(s.QueuedPacks, id) }, false); err != nil {
			return err
		}
		w.downloadQueue = append(w.downloadQueue, queuedDownload{source: source, pack: &pack})
		return nil
	}
	return w.startPackLocked(pack, source)
}

func (w *Workbench) startPackLocked(pack catalog.StylePack, source string) error {
	_, err := w.startLocked("download", msg.ActivityDownload, msg.Params{"name": pack.Name}, ptr(pack.ID), func(ctx context.Context) error {
		return w.downloadStylePack(ctx, pack, source)
	}, nil)
	return err
}

// startQueuedPackLocked 开始排到的风格包；排队期间取消了的跳过。调用方须持有 mu。
func (w *Workbench) startQueuedPackLocked(pack catalog.StylePack, source string) {
	if !slices.Contains(w.Store.Read().QueuedPacks, pack.ID) {
		return
	}
	if err := w.Store.Update(func(s *schema.State) {
		s.QueuedPacks = slices.DeleteFunc(s.QueuedPacks, func(id string) bool { return id == pack.ID })
	}, false); err != nil {
		return
	}
	if err := w.startPackLocked(pack, source); err != nil {
		diag.Log(w.Store.Root, "adapter.queue_start_failed", "pack", pack.ID, "error", diag.Error(err))
	}
}

// UnqueueStylePack 把排队的风格包移出队列；已经开始下载的不受影响。
func (w *Workbench) UnqueueStylePack(id string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.Store.Update(func(s *schema.State) {
		s.QueuedPacks = slices.DeleteFunc(s.QueuedPacks, func(queued string) bool { return queued == id })
	}, false)
}

func (w *Workbench) downloadStylePack(ctx context.Context, pack catalog.StylePack, source string) error {
	dir := engine.AdapterDir(w.Store.Root)
	have, err := w.ListAdapters()
	if err != nil {
		return err
	}
	// 两个阶段装在一个文件里的包，目录里同一文件按阶段各列一次：只下载一次，按阶段分别拆出，全部拆完再删临时文件。
	total, done := pack.Size(), int64(0)
	counted, fetched := map[string]bool{}, map[string]string{}
	count := func(file catalog.StylePackFile) {
		if !counted[file.SHA256] {
			counted[file.SHA256] = true
			done += file.Size
		}
	}
	for _, file := range pack.Files {
		if slices.ContainsFunc(have, func(a Adapter) bool { return a.Pack == pack.ID && a.Part == file.Part }) {
			count(file)
			continue
		}
		// 固定的临时名让中断的下载能续传；校验通过后改名或拆成新的适配器 ID。
		temp, ok := fetched[file.SHA256]
		if _, e := os.Stat(temp); !ok || e != nil {
			url, err := file.URL(source)
			if err != nil {
				return err
			}
			temp = filepath.Join(dir, ".pack-"+pack.ID+"-"+file.SHA256[:12]+".safetensors")
			base := done
			if counted[file.SHA256] {
				base -= file.Size
			}
			if err = download.File(ctx, w.client, url, temp, file.SHA256, file.Size, func(received, _ int64) {
				w.progressOf("download", msg.ActivityDownloading, msg.Params{"name": pack.Name}, base+received, total)
			}); err != nil {
				return err
			}
			fetched[file.SHA256] = temp
		}
		a := Adapter{ID: schema.NewID(), Name: pack.Name, Size: file.Size, Part: file.Part, Pack: pack.ID, CreatedAt: time.Now().UTC()}
		dest := filepath.Join(dir, a.ID+".safetensors")
		if a.Size, err = settlePackFile(temp, dest, file.Part); err != nil {
			_ = os.Remove(temp)
			return err
		}
		if err = saveAdapter(dir, a); err != nil {
			_ = os.Remove(dest)
			return err
		}
		count(file)
		diag.Log(w.Store.Root, "adapter.downloaded", "adapter_id", a.ID, "pack", pack.ID, "part", a.Part)
	}
	for _, temp := range fetched {
		_ = os.Remove(temp)
	}
	return nil
}

// settlePackFile 把下载好的风格包文件放到适配器位置：只有这一个阶段、内核能原样用的直接改名，
// 别的（两阶段合一、ComfyUI、conceptmod）按阶段改写成内核的名字，临时文件留给调用方删。文件里没有包里写的阶段时报错。
func settlePackFile(temp, dest, part string) (int64, error) {
	f, err := os.Open(temp)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	info, err := f.Stat()
	var file *engine.AdapterFile
	if err == nil {
		file, err = engine.ReadAdapter(f, info.Size())
	}
	if err == nil && len(file.Parts[part]) == 0 {
		err = msg.Err(msg.ErrAdapterWrongPart, nil)
	}
	if err != nil {
		return 0, err
	}
	if file.Verbatim() {
		// Windows 不能给打开着的文件改名，先关上；defer 再关一次无妨。
		if err = f.Close(); err != nil {
			return 0, err
		}
		return info.Size(), os.Rename(temp, dest)
	}
	return copyAdapter(dest, func(out io.Writer) error { return file.WritePart(out, f, part) })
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
