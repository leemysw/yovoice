package workbench

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"yovoice/internal/audio"
	"yovoice/internal/msg"
	"yovoice/internal/schema"
	"yovoice/internal/score"
	"yovoice/internal/testkit"
)

// packagedTools 把系统的 FFmpeg 放到测试程序旁的 tools 目录，让流程像安装包里一样找到它；测试结束后移除。
func packagedTools(t *testing.T) {
	t.Helper()
	ffmpeg, prober := mediaTools(t)
	executable, e := os.Executable()
	must(t, e)
	dir := filepath.Join(filepath.Dir(executable), "tools")
	must(t, os.Mkdir(dir, 0700))
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	// Windows 上可执行文件带 .exe，沿用原文件的扩展名。
	must(t, os.Symlink(ffmpeg, filepath.Join(dir, "ffmpeg"+filepath.Ext(ffmpeg))))
	must(t, os.Symlink(prober, filepath.Join(dir, "ffprobe"+filepath.Ext(prober))))
}

// adaptWorkbench 准备一个语音版本、一个歌曲版本和两个音色（后一个带原文），models 是要装上的工具模型。
func adaptWorkbench(t *testing.T, models ...string) (w *Workbench, speech, song schema.Generation) {
	w, draft := yueWorkbench(t)
	text := schema.DefaultDraft()
	text.Text, text.Title = "你好", "问候"
	speech = schema.Generation{ID: schema.NewID(), Title: "问候", FileName: "speech.wav", Duration: 2, Settings: text}
	song = schema.Generation{ID: schema.NewID(), Title: "夏夜", FileName: "song.wav", Duration: 2, Settings: draft}
	for _, path := range []string{"outputs/speech.wav", "outputs/song.wav", "voices/a.wav", "voices/b.wav"} {
		must(t, audio.WriteMono(filepath.Join(w.Store.Root, path), tone(2, 24000), 24000))
	}
	must(t, w.Store.Update(func(s *schema.State) {
		s.Drafts = []schema.Draft{text, draft}
		s.History = []schema.Generation{speech, song}
		s.Voices = []schema.Voice{{ID: schema.NewID(), Name: "甲", FileName: "a.wav", Duration: 2}, {ID: schema.NewID(), Name: "乙", FileName: "b.wav", Duration: 2, ReferenceText: "参考原文"}}
		for _, id := range models {
			path := filepath.Join(w.Store.Root, "models", id+".gguf")
			must(t, os.WriteFile(path, nil, 0600))
			s.Models = append(s.Models, schema.InstalledModel{ID: id, Path: path})
		}
	}, true))
	return w, speech, song
}

// 开始前就拒绝做不了的请求，上传的录音不残留。
func TestAdaptValidation(t *testing.T) {
	w, speech, song := adaptWorkbench(t)
	voices := w.Store.Read().Voices
	lyrics := "[Verse]\n春风吹过\n\n夜色温柔"
	for name, c := range map[string]struct {
		run  func() error
		code msg.Code
	}{
		"没选音色":    {func() error { return w.ConvertVoice(AdaptRequest{ID: speech.ID}, nil) }, msg.ErrVoiceRequired},
		"歌曲不能换音色": {func() error { return w.ConvertVoice(AdaptRequest{ID: song.ID, VoiceID: voices[0].ID}, nil) }, msg.ErrAdaptSource},
		"换音色没装模型": {func() error { return w.ConvertVoice(AdaptRequest{ID: speech.ID, VoiceID: voices[0].ID}, nil) }, msg.ErrConvertModelRequired},
		"没有新歌词": {func() error {
			return w.Relyric(AdaptRequest{ID: song.ID, VoiceID: voices[1].ID, Lyrics: "[Verse]"}, nil)
		}, msg.ErrMusicLyricsRequired},
		"音色没有原文":   {func() error { return w.Relyric(AdaptRequest{ID: song.ID, VoiceID: voices[0].ID, Lyrics: lyrics}, nil) }, msg.ErrReferenceTextRequired},
		"改词没装模型":   {func() error { return w.Relyric(AdaptRequest{ID: song.ID, VoiceID: voices[1].ID, Lyrics: lyrics}, nil) }, msg.ErrRelyricModelRequired},
		"没有版本也没录音": {func() error { return w.ConvertVoice(AdaptRequest{VoiceID: voices[0].ID}, nil) }, msg.ErrRequestInvalid},
		"上传后没装模型": {func() error {
			return w.ConvertVoice(AdaptRequest{VoiceID: voices[0].ID, Name: "录音.wav"}, bytes.NewReader(wav()))
		}, msg.ErrConvertModelRequired},
	} {
		if e := c.run(); !isCode(e, c.code) {
			t.Errorf("%s：%v", name, e)
		}
	}
	entries, _ := filepath.Glob(filepath.Join(w.Store.Root, "runtime", "*"))
	if len(entries) != 0 {
		t.Fatalf("上传文件没有清理：%v", entries)
	}
}

// 换音色和改词换唱都存成所属作品的新版本，只换音色和歌词，设置仍是能重新生成的作品设置；上传的录音归入指定作品。
func TestAdaptGenerations(t *testing.T) {
	packagedTools(t)
	w, speech, song := adaptWorkbench(t, "cosyvoice3-0.5b-q8", "yingmusic-singer-plus-q8")
	voice, seed := w.Store.Read().Voices[1], 7
	finish := func(e error) schema.Generation {
		t.Helper()
		must(t, e)
		<-w.Done()
		s := w.Store.Read()
		if s.Activity.Status != "completed" {
			t.Fatalf("%+v", s.Activity)
		}
		return s.History[0]
	}
	g := finish(w.ConvertVoice(AdaptRequest{ID: speech.ID, VoiceID: voice.ID, Seed: &seed}, nil))
	if g.Adapted != "voice" || g.AdaptedFrom != speech.ID || g.AdaptedModel != "cosyvoice3-0.5b-q8" || g.Settings.ID != speech.Settings.ID || g.Settings.ModelID != speech.Settings.ModelID || g.Settings.Text != "你好" || *g.Settings.VoiceID != voice.ID || *g.Seed != 7 || g.Duration <= 0 {
		t.Fatalf("%+v", g)
	}
	g = finish(w.ConvertVoice(AdaptRequest{ProjectID: speech.Settings.ID, VoiceID: voice.ID, Name: "采访.wav"}, bytes.NewReader(wav())))
	if g.Title != "采访" || g.AdaptedFrom != "" || g.Settings.ID != speech.Settings.ID || g.Settings.Text != "" {
		t.Fatalf("%+v", g)
	}
	g = finish(w.Relyric(AdaptRequest{ID: song.ID, VoiceID: voice.ID, Lyrics: "[Verse]\n春风吹过\n\n夜色温柔\n", Acapella: true}, nil))
	if g.Adapted != "lyrics" || g.AdaptedModel != "yingmusic-singer-plus-q8" || g.Settings.Lyrics != "[Verse]\n春风吹过\n\n夜色温柔" || g.Settings.ModelID != "yue2-3b-q8" || g.Settings.ID != song.Settings.ID {
		t.Fatalf("%+v", g)
	}
	// 带伴奏的歌要先分离人声，没装分离模型时提示下载。
	if e := w.Relyric(AdaptRequest{ID: song.ID, VoiceID: voice.ID, Lyrics: "春风吹过"}, nil); !isCode(e, msg.ErrRelyricSeparatorRequired) {
		t.Fatal(e)
	}
}

// 装了节拍检测模型时用听出的拍点，存在原样 MIDI 旁；改节拍时读回来，清理时两个文件都保留。
func TestHeardBeats(t *testing.T) {
	packagedTools(t)
	w, _, song := adaptWorkbench(t, "beat-this-small-f32")
	path, e := w.MediaFile("outputs", song.ID)
	must(t, e)
	heard := w.hearBeats(context.Background(), w.Store.Read(), path)
	if len(heard.Beats) != 24 || len(heard.Downbeats) != 8 {
		t.Fatalf("%+v", heard)
	}
	d := schema.DefaultDraft()
	d.Kind, d.ModelID, d.Text = "score", "musescore-general-sf2", ""
	d.Score = &schema.Score{Tempo: 100, TimeSignature: []int{4, 4}}
	d.Transcription = &schema.ScoreTranscription{SourceID: song.ID, FileName: d.ID + transcribedSuffix, Heard: true}
	must(t, os.WriteFile(filepath.Join(w.Store.Root, "outputs", d.Transcription.FileName), waltz(t), 0600))
	must(t, os.WriteFile(filepath.Join(w.Store.Root, "outputs", d.Transcription.BeatsFile()), []byte(testkit.HeardBeats()), 0600))
	must(t, w.Store.Update(func(s *schema.State) { s.Drafts = append(s.Drafts, d) }, true))
	result, e := w.RetimeScore(d.ID, schema.ScoreTiming{}, *d.Score)
	must(t, e)
	if result.Score.TimeSignature[0] != 3 || result.Score.Tempo < 99 || result.Score.Tempo > 101 {
		t.Fatalf("应按听出的三拍子排小节：%v %v", result.Score.TimeSignature, result.Score.Tempo)
	}
	refs := w.Store.Read().MediaRefs()["outputs"]
	if !refs[d.Transcription.FileName] || !refs[d.Transcription.BeatsFile()] {
		b, _ := json.Marshal(refs)
		t.Fatal(string(b))
	}
}

// waltz 每拍一个同样的音，单靠音符分不出三拍子。
func waltz(t *testing.T) []byte {
	raw := schema.Score{Tempo: 120, TimeSignature: []int{4, 4}, Tracks: []schema.ScoreTrack{{ID: "piano", Name: "Piano", Role: "piano"}}}
	for i := range 24 {
		beats := float64(i) * 1.2
		bar := int(beats/4) + 1
		raw.Tracks[0].Notes = append(raw.Tracks[0].Notes, schema.ScoreNote{Bar: bar, Beat: beats - float64(bar-1)*4 + 1, Pitch: 60, Length: 0.8, Velocity: 90})
	}
	midi, e := score.MIDI(raw)
	must(t, e)
	return midi
}
