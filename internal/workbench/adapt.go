package workbench

import (
	"context"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"yovoice/internal/audio"
	"yovoice/internal/catalog"
	"yovoice/internal/diag"
	"yovoice/internal/engine"
	"yovoice/internal/msg"
	"yovoice/internal/schema"
)

// 以现成音频为输入的两种处理，结果都存成所属作品的新版本：
//   - 换音色：CosyVoice 3 把一段说话录音换成音色库里的音色，内容、语气和节奏不变。
//   - 改词换唱：YingMusic-Singer-Plus 按原曲旋律、用音色库里的音色唱新歌词；带伴奏的歌先分离人声，唱完再叠回伴奏。

const (
	// convertEngine 是 CosyVoice 3 支持换音色的最低内核版本，高于模型本身的要求。
	convertEngine = "v0.9.9"
	// convertSeconds 是换音色录音的上限；convertReference 是参考音频取的开头秒数，更长不会更像，只会更慢。
	convertSeconds, convertReference = 600, 30
	// relyricSeconds 是旋律加参考音频的总长上限：模型一次最多处理 4096 帧，约 190 秒。
	relyricSeconds = 185
	// adaptUpload 是上传录音的大小上限；桌面端请求本身另有更小的限制。
	adaptUpload = 200 << 20
)

// AdaptRequest 描述一次处理。ID 是所用的版本；为空时处理上传的录音，Name 是它的文件名，结果归入作品 ProjectID。
type AdaptRequest struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	VoiceID   string `json:"voiceId"`
	Name      string `json:"name"`
	Seed      *int   `json:"seed"`
	// 以下只用于改词换唱。ReferenceText 为空时用音色自带的原文；Acapella 表示录音里只有人声，不用分离、也不叠伴奏。
	Lyrics        string `json:"lyrics"`
	ReferenceText string `json:"referenceText"`
	Acapella      bool   `json:"acapella"`
}

// adaptSource 是解析好的输入：path 是音频，settings 是新版本沿用的作品设置；upload 不为空时是要清理的临时文件。
type adaptSource struct {
	path, upload, title string
	settings            schema.Draft
	voice               schema.Voice
	voicePath           string
}

// adaptInput 找到要处理的音频和目标音色。要求调用方持有编辑锁；出错时上传文件已删除。
func (w *Workbench) adaptInput(s schema.State, r AdaptRequest, upload, kind string) (a adaptSource, e error) {
	a.upload = upload
	defer func() {
		if e != nil && upload != "" {
			_ = os.Remove(upload)
		}
	}()
	v := slices.IndexFunc(s.Voices, func(v schema.Voice) bool { return v.ID == r.VoiceID })
	if v < 0 {
		return a, msg.Err(msg.ErrVoiceRequired, nil)
	}
	a.voice = s.Voices[v]
	if a.voicePath, e = w.MediaFile("voices", a.voice.ID); e != nil {
		return a, e
	}
	if r.Seed != nil && *r.Seed < 0 {
		return a, msg.Err(msg.ErrRequestInvalid, nil)
	}
	if upload == "" {
		i := slices.IndexFunc(s.History, func(g schema.Generation) bool { return g.ID == r.ID })
		if i < 0 {
			return a, msg.Err(msg.ErrAudioMissing, nil)
		}
		source := s.History[i]
		if source.StemOf != "" || source.Segment != nil || projectKind(source.Settings) != kind {
			return a, msg.Err(msg.ErrAdaptSource, nil)
		}
		a.settings, a.title = source.Settings, source.Title
		a.path, e = w.MediaFile("outputs", source.ID)
		return a, e
	}
	a.path, a.title = upload, transcriptName(r.Name)
	if i := slices.IndexFunc(s.Drafts, func(d schema.Draft) bool { return d.ID == r.ProjectID }); i >= 0 {
		if a.settings = s.Drafts[i]; projectKind(a.settings) != kind {
			return a, msg.Err(msg.ErrAdaptSource, nil)
		}
	} else {
		a.settings = schema.DefaultDraft()
		if kind == "music" {
			a.settings.Kind = kind
			a.settings.ModelID = preferredModel(s, kind, "ace-step-1.5-turbo-q8")
		}
		a.settings.Title = a.title
	}
	// 上传的录音和作品正文无关，不把正文当成它的内容。
	a.settings.Text = ""
	return a, nil
}

// adapt 在后台执行 run 并把它写到 output 的结果存成新版本。
func (w *Workbench) adapt(a adaptSource, r AdaptRequest, kind string, activity msg.Code, model schema.InstalledModel, run func(ctx context.Context, dir, output string, seed int, progress func(msg.Code, msg.Params)) error) error {
	seed := int(rand.Int32N(1 << 30))
	if r.Seed != nil {
		seed = *r.Seed
	}
	a.settings.Timeline = nil
	a.settings.VoiceID = &a.voice.ID
	_, e := w.start("generate", activity, nil, &model.ID, func(ctx context.Context) error {
		if a.upload != "" {
			defer os.Remove(a.upload)
		}
		dir, e := w.workDir("adapt-")
		if e != nil {
			return e
		}
		defer os.RemoveAll(dir)
		result := filepath.Join(dir, "result.wav")
		if e = run(ctx, dir, result, seed, func(code msg.Code, params msg.Params) { w.progress(code, params, 0, 1) }); e != nil {
			return e
		}
		if e = ctx.Err(); e != nil {
			return e
		}
		duration, e := audio.Duration(result)
		if e != nil {
			return e
		}
		id := schema.NewID()
		file := outputFileName(id, time.Now(), outputSummary(a.settings.Text, a.title))
		path, e := w.Store.MediaPath("outputs", file)
		if e != nil {
			return e
		}
		if e = os.Rename(result, path); e != nil {
			return e
		}
		g := schema.Generation{ID: id, Title: a.title, FileName: file, CreatedAt: time.Now().UTC(), Duration: duration, Settings: a.settings, Seed: &seed,
			Adapted: kind, AdaptedFrom: r.ID, AdaptedModel: model.ID, Check: w.checkAudio(path, projectKind(a.settings), id)}
		if e = w.Store.Update(func(s *schema.State) { s.History = append([]schema.Generation{g}, s.History...) }, true); e != nil {
			_ = os.Remove(path)
			return e
		}
		diag.Log(w.Store.Root, "generation.adapted", "kind", kind, "model_id", model.ID, "project_id", a.settings.ID, "source_id", r.ID, "generation_id", id)
		return nil
	}, "", a.settings.ID)
	if e != nil && a.upload != "" {
		_ = os.Remove(a.upload)
	}
	return e
}

// receiveAdapt 把上传的录音写进临时文件；处理已有版本时 upload 为 nil，返回空路径。
func (w *Workbench) receiveAdapt(r AdaptRequest, upload io.Reader) (string, error) {
	if (upload == nil) != schema.ValidID(r.ID) {
		return "", msg.Err(msg.ErrRequestInvalid, nil)
	}
	if upload == nil {
		return "", nil
	}
	return w.receiveUpTo(upload, adaptUpload, msg.Err(msg.ErrAudioTooLarge, nil))
}

// ConvertVoice 把一个语音版本或上传的录音换成指定音色，不需要参考音频的原文。
func (w *Workbench) ConvertVoice(r AdaptRequest, upload io.Reader) error {
	file, e := w.receiveAdapt(r, upload)
	if e != nil {
		return e
	}
	w.edit.Lock()
	defer w.edit.Unlock()
	s := w.Store.Read()
	a, e := w.adaptInput(s, r, file, "text")
	if e != nil {
		return e
	}
	fail := func(e error) error {
		if file != "" {
			_ = os.Remove(file)
		}
		return e
	}
	model, e := w.toolModel(s, "cosyvoice3")
	if e != nil {
		return fail(toolMissing(e, msg.ErrConvertModelRequired))
	}
	if !catalog.VersionAtLeast(schema.Deref(s.RuntimeVersion), convertEngine) {
		return fail(msg.Err(msg.ErrEngineUpgradeRequired, msg.Params{"version": convertEngine}))
	}
	converter, e := audio.Converter()
	if e != nil {
		return fail(e)
	}
	return w.adapt(a, r, "voice", msg.ActivityConvertVoice, model, func(ctx context.Context, dir, output string, seed int, progress func(msg.Code, msg.Params)) error {
		input, reference := filepath.Join(dir, "input.wav"), filepath.Join(dir, "reference.wav")
		if e := audio.ConvertWithLimit(ctx, converter, a.path, input, convertSeconds); e != nil {
			return e
		}
		if seconds, e := audio.Duration(input); e != nil {
			return e
		} else if seconds > convertSeconds {
			return msg.Err(msg.ErrAudioDuration, nil)
		}
		if e := audio.ConvertTrack(ctx, converter, a.voicePath, reference, 0, 1, 24000, convertReference); e != nil {
			return e
		}
		return w.engine.ConvertVoice(ctx, *s.RuntimePath, model, s.Preferences.Backend, input, reference, output, seed, progress)
	})
}

// Relyric 按一首歌（版本或上传的录音）的旋律，用指定音色唱新歌词。
func (w *Workbench) Relyric(r AdaptRequest, upload io.Reader) error {
	if engine.SungLines(r.Lyrics) == "" {
		return msg.Err(msg.ErrMusicLyricsRequired, nil)
	}
	file, e := w.receiveAdapt(r, upload)
	if e != nil {
		return e
	}
	w.edit.Lock()
	defer w.edit.Unlock()
	s := w.Store.Read()
	a, e := w.adaptInput(s, r, file, "music")
	if e != nil {
		return e
	}
	fail := func(e error) error {
		if file != "" {
			_ = os.Remove(file)
		}
		return e
	}
	reference := strings.TrimSpace(r.ReferenceText)
	if reference == "" {
		reference = strings.TrimSpace(a.voice.ReferenceText)
	}
	if reference == "" {
		return fail(msg.Err(msg.ErrReferenceTextRequired, nil))
	}
	model, e := w.toolModel(s, "yingmusic_singer_plus")
	if e != nil {
		return fail(toolMissing(e, msg.ErrRelyricModelRequired))
	}
	var splitter schema.InstalledModel
	if !r.Acapella {
		if splitter, e = w.toolModel(s, "bs_roformer", "lyric_align"); e != nil {
			return fail(toolMissing(e, msg.ErrRelyricSeparatorRequired))
		}
	}
	converter, e := audio.Converter()
	if e != nil {
		return fail(e)
	}
	a.settings.Lyrics, a.settings.Instrumental = strings.TrimSpace(r.Lyrics), false
	return w.adapt(a, r, "lyrics", msg.ActivityRelyric, model, func(ctx context.Context, dir, output string, seed int, progress func(msg.Code, msg.Params)) error {
		mix := filepath.Join(dir, "mix.wav")
		if e := audio.ConvertTrack(ctx, converter, a.path, mix, 0, 2, engine.StemRate, relyricSeconds+1); e != nil {
			return e
		}
		song, e := audio.Duration(mix)
		if e != nil {
			return e
		}
		if song+a.voice.Duration > relyricSeconds {
			return msg.Err(msg.ErrRelyricDuration, msg.Params{"seconds": relyricSeconds})
		}
		// 英文要用 eSpeak 注音，和 Kokoro 共用一份发音库；第一次用到时下载。
		if engine.NeedsPhonemizer(r.Lyrics + reference) {
			if e := w.installKokoro(ctx, s.Preferences.DownloadSource, func(received, total int64) {
				w.progress(msg.ActivityDownloading, msg.Params{"name": "eSpeak NG"}, received, total)
			}); e != nil {
				return e
			}
		}
		request := engine.RelyricRequest{Melody: mix, Reference: a.voicePath, ReferenceText: reference, Lyrics: r.Lyrics, Seed: seed}
		if r.Acapella {
			return w.engine.Relyric(ctx, *s.RuntimePath, model, s.Preferences.Backend, request, output, progress)
		}
		vocals, backing, sung := filepath.Join(dir, "vocals.wav"), filepath.Join(dir, "backing.wav"), filepath.Join(dir, "sung.wav")
		if e := w.engine.SplitVocals(ctx, *s.RuntimePath, splitter, s.Preferences.Backend, mix, vocals, backing, false, progress); e != nil {
			return e
		}
		// 纯音乐或前奏里没有旋律可以跟，唱出来只会是原曲，不如直接说明。
		if silent, e := audio.Silent(mix, vocals); e != nil {
			return e
		} else if silent {
			return msg.Err(msg.ErrRelyricNoVocals, nil)
		}
		request.Melody = vocals
		if e := w.engine.Relyric(ctx, *s.RuntimePath, model, s.Preferences.Backend, request, sung, progress); e != nil {
			return e
		}
		return audio.ReplaceVocals(backing, vocals, sung, output)
	})
}
