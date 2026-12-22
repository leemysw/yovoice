package workbench

import (
	"math"
	"os"
	"testing"
	"yovoice/internal/msg"
	"yovoice/internal/schema"
	"yovoice/internal/score"
)

// 转出的作品记着原样 MIDI：改节拍时从它重排并沿用声部设置；界面保存不能改来源；删除作品时原样 MIDI 一起删。
func TestRetimeTranscribedScore(t *testing.T) {
	w, err := New(t.TempDir())
	must(t, err)
	defer w.Close()
	// 模型写出的 MIDI 固定 120 BPM；这首歌实际是 100 BPM，每拍一个底鼓，每小节第一拍一个低音。
	raw := schema.Score{Tempo: 120, TimeSignature: []int{4, 4}, Tracks: []schema.ScoreTrack{
		{ID: "drums", Name: "Drums", Role: "drums", Drums: true},
		{ID: "bass", Name: "Bass", Role: "bass", Program: 33},
	}}
	for i := range 96 {
		at := 0.9 + float64(i)*0.6
		beats := at * 2
		bar := int(beats/4) + 1
		beat := beats - float64(bar-1)*4 + 1
		raw.Tracks[0].Notes = append(raw.Tracks[0].Notes, schema.ScoreNote{Bar: bar, Beat: math.Round(beat*1000) / 1000, Pitch: 36, Length: 0.2, Velocity: 100})
		if i%4 == 0 {
			raw.Tracks[1].Notes = append(raw.Tracks[1].Notes, schema.ScoreNote{Bar: bar, Beat: math.Round(beat*1000) / 1000, Pitch: 40, Length: 2, Velocity: 90})
		}
	}
	midi, err := score.MIDI(raw)
	must(t, err)
	sc, retimed, err := rebarMIDI(midi, 0, schema.HeardBeats{}, schema.ScoreTiming{})
	must(t, err)
	if math.Abs(sc.Tempo-100) > 0.5 || !retimed.Steady {
		t.Fatalf("应排成匀速 100 BPM，得到 %g（匀速 %v）", sc.Tempo, retimed.Steady)
	}
	d := schema.DefaultDraft()
	d.Kind, d.Text, d.ModelID, d.Score = "score", "", "musescore-general-sf2", &sc
	d.Transcription = &schema.ScoreTranscription{SourceID: schema.NewID(), FileName: d.ID + transcribedSuffix, Steady: true}
	path, err := w.Store.MediaPath("outputs", d.Transcription.FileName)
	must(t, err)
	must(t, os.WriteFile(path, midi, 0600))
	must(t, w.saveDraft(d))

	// 界面改了贝斯的音色，再把速度加倍：音符重排，音色保留。
	current := sc
	current.Tracks = append([]schema.ScoreTrack{}, sc.Tracks...)
	current.Tracks[1].Program = 38
	result, err := w.RetimeScore(d.ID, schema.ScoreTiming{Scale: 2}, current)
	must(t, err)
	if math.Abs(result.Score.Tempo-200) > 1 || result.Score.Tracks[1].Program != 38 {
		t.Fatalf("加倍后应约为 200 BPM 并保留音色，得到 %g、音色 %d", result.Score.Tempo, result.Score.Tracks[1].Program)
	}

	// 界面保存时只能改节拍修正，来源和原样文件名沿用已存的；新作品不能自己带来源。
	edited := d
	edited.Score = &result.Score
	edited.Transcription = &schema.ScoreTranscription{SourceID: "x", FileName: "other.wav", Timing: schema.ScoreTiming{Scale: 2}}
	must(t, w.SaveDraft(edited))
	saved := draftByID(t, w, d.ID).Transcription
	if saved.FileName != d.Transcription.FileName || saved.SourceID != d.Transcription.SourceID || saved.Timing.Scale != 2 {
		t.Fatalf("来源应沿用已存的、节拍修正用新的，得到 %+v", saved)
	}
	fresh := schema.DefaultDraft()
	fresh.Transcription = &schema.ScoreTranscription{FileName: "song.wav"}
	must(t, w.SaveDraft(fresh))
	if draftByID(t, w, fresh.ID).Transcription != nil {
		t.Fatal("新作品不应带上转为 MIDI 的来源")
	}

	if _, err = w.RetimeScore(d.ID, schema.ScoreTiming{Scale: 3}, current); !isCode(err, msg.ErrRequestInvalid) {
		t.Fatalf("不支持的修正应拒绝：%v", err)
	}
	if _, err = w.RetimeScore(fresh.ID, schema.ScoreTiming{}, current); !isCode(err, msg.ErrMidiSourceMissing) {
		t.Fatalf("不是转出的作品应说明没有来源：%v", err)
	}
	must(t, w.DeleteDraft(d.ID))
	if _, err = os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("删除作品后原样 MIDI 应一起删除：%v", err)
	}
}

func draftByID(t *testing.T, w *Workbench, id string) schema.Draft {
	t.Helper()
	for _, d := range w.Store.Read().Drafts {
		if d.ID == id {
			return d
		}
	}
	t.Fatalf("找不到作品 %s", id)
	return schema.Draft{}
}

func TestTempoHint(t *testing.T) {
	scoreVersion := schema.Generation{Settings: schema.Draft{Score: &schema.Score{Tempo: 92}}}
	ace := schema.Generation{Settings: schema.Draft{SynthesisSettings: schema.SynthesisSettings{ModelOptions: map[string]map[string]any{"ace_step": {"bpm": float64(128)}}}}}
	none := schema.Generation{}
	for _, c := range []struct {
		g    schema.Generation
		want float64
	}{{scoreVersion, 92}, {ace, 128}, {none, 0}} {
		if got := tempoHint(c.g); got != c.want {
			t.Fatalf("速度提示应为 %g，得到 %g", c.want, got)
		}
	}
}
