package workbench

import (
	"os"
	"slices"
	"yovoice/internal/catalog"
	"yovoice/internal/msg"
	"yovoice/internal/schema"
	"yovoice/internal/score"
)

// transcribedSuffix 是转为 MIDI 时模型原样输出的文件名后缀，放在 outputs 目录，文件名前缀是作品 ID。
const transcribedSuffix = ".transcribed.mid"

// midiModel 选转为 MIDI 的模型：指定了就用指定的，否则用装了的最大的 MuScriptor（大模型听得更准）。
func (w *Workbench) midiModel(s schema.State, id string) (schema.InstalledModel, error) {
	if id == "" {
		var size int64
		for _, m := range s.Models {
			if p, e := catalog.Lookup(m.ID); e == nil && p.Family == "muscriptor" && p.Size > size {
				id, size = m.ID, p.Size
			}
		}
		if id == "" {
			return schema.InstalledModel{}, msg.Err(msg.ErrMidiModelRequired, nil)
		}
	} else if p, e := catalog.Lookup(id); e != nil || p.Family != "muscriptor" {
		return schema.InstalledModel{}, msg.Err(msg.ErrModelUnsupported, nil)
	}
	return w.engineModel(s, id)
}

// tempoHint 是来源版本生成时用的速度：编曲渲染的版本看乐谱，ACE-Step 看 bpm 选项，YuE2 看旋律谱的 Q:；都没有时为 0。
func tempoHint(g schema.Generation) float64 {
	d := g.Settings
	if d.Score != nil {
		return d.Score.Tempo
	}
	for _, options := range d.ModelOptions {
		if bpm, ok := options["bpm"].(float64); ok && bpm > 0 {
			return bpm
		}
	}
	if d.Abc != "" {
		if abc, e := score.ParseABC(d.Abc); e == nil {
			return float64(abc.Tempo)
		}
	}
	return 0
}

// rebarMIDI 读模型原样给出的 MIDI，按节拍排小节并整理音符；返回乐谱和这次排出的结果（匀速、网格、开头偏移）。
func rebarMIDI(midi []byte, hint float64, timing schema.ScoreTiming) (schema.Score, RetimeResult, error) {
	raw, e := score.FromTranscribedMIDI(midi)
	if e != nil {
		return schema.Score{}, RetimeResult{}, e
	}
	sc, grid, e := score.Rebar(raw, hint, timing)
	return sc, RetimeResult{Steady: !grid.Rubato, Grid: grid.Grid, Offset: grid.Offset}, e
}

// RetimeResult 是改节拍后的乐谱：Steady 表示检测到的拍子是匀速的，Grid 是实际对齐到的每拍等分数，
// Offset 是去掉开头空小节后乐谱起点对应原曲的秒数。
type RetimeResult struct {
	Score  schema.Score `json:"score"`
	Steady bool         `json:"steady"`
	Grid   int          `json:"grid"`
	Offset float64      `json:"offset"`
}

// apply 把排出的结果记到转录来源上。
func (r RetimeResult) apply(t *schema.ScoreTranscription) {
	t.Steady, t.Grid, t.Offset = r.Steady, r.Grid, r.Offset
}

// RetimeScore 按用户对节拍的修正，从转出时的原样 MIDI 重排小节。current 是编辑器里的乐谱，
// 同一声部的名字、音色、电平、声像等设置沿用它的；音符换成重排后的。不保存，界面当作一次编辑放进作品，可以撤销。
func (w *Workbench) RetimeScore(projectID string, timing schema.ScoreTiming, current schema.Score) (RetimeResult, error) {
	if !schema.ValidID(projectID) || !timing.Valid() {
		return RetimeResult{}, msg.Err(msg.ErrRequestInvalid, nil)
	}
	s := w.Store.Read()
	i := slices.IndexFunc(s.Drafts, func(d schema.Draft) bool { return d.ID == projectID })
	if i < 0 || s.Drafts[i].Transcription == nil {
		return RetimeResult{}, msg.Err(msg.ErrMidiSourceMissing, nil)
	}
	transcription := s.Drafts[i].Transcription
	path, e := w.Store.MediaPath("outputs", transcription.FileName)
	if e != nil {
		return RetimeResult{}, e
	}
	midi, e := os.ReadFile(path)
	if e != nil {
		return RetimeResult{}, msg.Err(msg.ErrMidiSourceMissing, nil)
	}
	sc, result, e := rebarMIDI(midi, transcription.Hint, timing)
	if e != nil {
		return RetimeResult{}, e
	}
	for k, track := range sc.Tracks {
		if j := slices.IndexFunc(current.Tracks, func(t schema.ScoreTrack) bool { return t.ID == track.ID }); j >= 0 {
			kept := current.Tracks[j]
			kept.Notes = track.Notes
			sc.Tracks[k] = kept
		}
	}
	if current.Key != "" {
		sc.Key = current.Key
	}
	result.Score = sc
	return result, nil
}
