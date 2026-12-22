package engine

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"yovoice/internal/audio"
	"yovoice/internal/catalog"
	"yovoice/internal/msg"
	"yovoice/internal/schema"
)

// 以一段现成音频为输入的三种处理：换音色（CosyVoice 3）、改词换唱（YingMusic-Singer-Plus）和节拍检测（Beat This!）。

// tool 启动 m 并运行一次请求；family 不符时拒绝。prepare 可以在启动前调整模型定义（任务、会话参数）。
func (e *Engine) tool(ctx context.Context, executable string, m schema.InstalledModel, backend, family string, prepare func(*catalog.ModelPackage), request map[string]any, activity msg.Code, progress func(msg.Code, msg.Params)) (result taskResult, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	defer func() {
		if err != nil {
			e.stop()
		}
	}()
	definition, err := catalog.Lookup(m.ID)
	if err != nil {
		return result, err
	}
	if definition.Family != family {
		return result, msg.Err(msg.ErrModelUnsupported, nil)
	}
	if prepare != nil {
		prepare(&definition)
	}
	if err = e.start(ctx, executable, m.Path, definition, backend, false, 0, progress); err != nil {
		return result, err
	}
	progress(activity, nil)
	return e.run(ctx, map[string]any{"model": "index", "request": request})
}

// saveAudio 把结果里的音频写到 output，写完才改名，读取方不会看到半个文件。
func (r taskResult) saveAudio(output string) error {
	if r.Audio == "" {
		return msg.Err(msg.ErrEngineNoAudio, nil)
	}
	wav, err := base64.StdEncoding.DecodeString(r.Audio)
	if err != nil {
		return err
	}
	part := output + ".part"
	defer os.Remove(part)
	if err = os.WriteFile(part, wav, 0600); err != nil {
		return err
	}
	if _, err = audio.Duration(part); err != nil {
		return err
	}
	return os.Rename(part, output)
}

// ConvertVoice 用 CosyVoice 3 把 input 里的说话声换成 reference 的音色，内容、语气和节奏不变。
// 与文字转语音共用同一个模型文件，只是以 vc 任务启动，不需要参考音频的原文。
func (e *Engine) ConvertVoice(ctx context.Context, executable string, m schema.InstalledModel, backend, input, reference, output string, seed int, progress func(msg.Code, msg.Params)) error {
	result, err := e.tool(ctx, executable, m, backend, "cosyvoice3", func(p *catalog.ModelPackage) { p.Task = "vc" },
		map[string]any{"audio": input, "voice_ref": reference, "options": map[string]any{"seed": seed}}, msg.ActivityConvertVoice, progress)
	if err != nil {
		return err
	}
	return result.saveAudio(output)
}

// RelyricRequest 是一次改词换唱：Melody 是只有人声的旋律录音，Reference 是音色参考，ReferenceText 是它的原文。
type RelyricRequest struct {
	Melody, Reference, ReferenceText, Lyrics string
	Seed                                     int
}

// Relyric 用 YingMusic-Singer-Plus 按 Melody 的旋律唱新歌词，输出只有人声，时长与 Melody 相同。
// 歌词或原文里有英文时要用 eSpeak 注音，与 Kokoro 共用同一份发音库。
func (e *Engine) Relyric(ctx context.Context, executable string, m schema.InstalledModel, backend string, r RelyricRequest, output string, progress func(msg.Code, msg.Params)) error {
	lyrics := SungLines(r.Lyrics)
	if lyrics == "" {
		return msg.Err(msg.ErrMusicLyricsRequired, nil)
	}
	ready := KokoroReady(e.root)
	if !ready && NeedsPhonemizer(lyrics+r.ReferenceText) {
		return msg.Err(msg.ErrRuntimeMissing, nil)
	}
	result, err := e.tool(ctx, executable, m, backend, "yingmusic_singer_plus", func(p *catalog.ModelPackage) {
		if ready {
			dir := KokoroDir(e.root)
			p.SessionOptions = map[string]string{
				"yingmusic_singer_plus.espeak_library_path": filepath.Join(dir, KokoroLibraries()[0]),
				"yingmusic_singer_plus.espeak_data_path":    filepath.Join(dir, "espeak-ng-data"),
			}
		}
	}, map[string]any{"audio": r.Melody, "voice_ref": r.Reference, "text": lyrics,
		"options": map[string]any{"reference_text": strings.TrimSpace(r.ReferenceText), "seed": r.Seed}}, msg.ActivityRelyric, progress)
	if err != nil {
		return err
	}
	return result.saveAudio(output)
}

// NeedsPhonemizer 判断文字里有没有拉丁字母：有就要用 eSpeak 注音。
func NeedsPhonemizer(text string) bool {
	return strings.ContainsFunc(text, func(r rune) bool { return unicode.Is(unicode.Latin, r) })
}

// SungLines 去掉 [Verse] 这类段落标记和空行，按引擎的约定用 | 连接各行。
func SungLines(lyrics string) string {
	var lines []string
	for _, line := range strings.Split(lyrics, "\n") {
		line = strings.TrimSpace(strings.ReplaceAll(line, "|", " "))
		if line == "" || strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			continue
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "|")
}

// TrackBeats 用 Beat This! 从 wav 听出每一拍和每小节第一拍的秒数。
func (e *Engine) TrackBeats(ctx context.Context, executable string, m schema.InstalledModel, backend, wav string, progress func(msg.Code, msg.Params)) (schema.HeardBeats, error) {
	var beats schema.HeardBeats
	result, err := e.tool(ctx, executable, m, backend, "beat_this", nil,
		map[string]any{"audio": wav, "options": map[string]string{"output_format": "json"}}, msg.ActivityTrackBeats, progress)
	if err != nil {
		return beats, err
	}
	for _, a := range result.Artifacts {
		b, err := base64.StdEncoding.DecodeString(a.Payload)
		if err == nil && json.Unmarshal(b, &beats) == nil && len(beats.Beats) > 0 {
			return beats, nil
		}
	}
	return schema.HeardBeats{}, nil
}
