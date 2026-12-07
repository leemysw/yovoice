package workbench

import (
	"context"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"time"
	"yovoice/internal/audio"
	"yovoice/internal/diag"
	"yovoice/internal/engine"
	"yovoice/internal/msg"
	"yovoice/internal/schema"
)

// 精确复现：YuE2 版本旁边存着语义 token（作曲、编曲、唱法），复现时只换 NAR 渲染的种子和步数，
// 旋律、节奏和歌词位置都不变，适合“这版写得好，就是音色有点糊或有杂音”的时候换个渲染。

// replayMaxSteps 是渲染步数的上限，和作品设置里 num_inference_steps 的范围一致。
const replayMaxSteps = 64

// ReplayGeneration 按版本 id 存下的语义 token 重新渲染一版，存成同一作品的新版本。
// seed 为空时随机；steps 为 0 时沿用原设置。
func (w *Workbench) ReplayGeneration(id string, seed *int, steps int) error {
	if !schema.ValidID(id) {
		return msg.Err(msg.ErrAudioIDInvalid, nil)
	}
	if steps < 0 || steps > replayMaxSteps || (seed != nil && *seed < 0) {
		return msg.Err(msg.ErrMusicParams, nil)
	}
	w.edit.Lock()
	defer w.edit.Unlock()
	s := w.Store.Read()
	i := slices.IndexFunc(s.History, func(g schema.Generation) bool { return g.ID == id })
	if i < 0 {
		return msg.Err(msg.ErrAudioMissing, nil)
	}
	source := s.History[i]
	if !source.Semantic || !isYuE(source.Settings.ModelID) {
		return msg.Err(msg.ErrReplaySource, nil)
	}
	original, e := w.Store.MediaPath("outputs", source.FileName)
	if e != nil {
		return e
	}
	sidecar := original + engine.SemanticSuffix
	if _, e = os.Stat(sidecar); e != nil {
		return msg.Err(msg.ErrReplaySource, nil)
	}
	if !RuntimeReady(s) {
		return msg.Err(msg.ErrRuntimeRequired, nil)
	}
	m := slices.IndexFunc(s.Models, func(m schema.InstalledModel) bool { return m.ID == source.Settings.ModelID })
	if m < 0 {
		return msg.Err(msg.ErrModelRequired, nil)
	}
	model := s.Models[m]
	if e = modelEngineReady(s, model.ID); e != nil {
		return e
	}
	if installing(s, model.ID) {
		return msg.Err(msg.ErrBusy, nil)
	}
	value := int(rand.Int32N(1 << 30))
	if seed != nil {
		value = *seed
	}
	settings := source.Settings
	// 新版本的设置记下这次实际用的步数，和其他版本一样能看出是怎么渲染的。
	if steps > 0 {
		options := maps.Clone(settings.ModelOptions)
		if options == nil {
			options = map[string]map[string]any{}
		}
		yue := maps.Clone(options["yue2"])
		if yue == nil {
			yue = map[string]any{}
		}
		yue["num_inference_steps"] = float64(steps)
		options["yue2"] = yue
		settings.ModelOptions = options
	}
	_, e = w.start("generate", msg.ActivityReplay, nil, &model.ID, func(ctx context.Context) error {
		newID := schema.NewID()
		file := outputFileName(newID, time.Now(), outputSummary(settings.Text, settings.Title))
		path, e := w.Store.MediaPath("outputs", file)
		if e != nil {
			return e
		}
		keep := false
		defer func() {
			if !keep {
				_ = os.Remove(path)
				_ = os.Remove(path + engine.SemanticSuffix)
			}
		}()
		if e = w.engine.Replay(ctx, *s.RuntimePath, model, s.Preferences.Backend, performanceFirst(s), settings, sidecar, value, steps, path, func(code msg.Code, params msg.Params) { w.progress(code, params, 0, 1) }); e != nil {
			return e
		}
		duration, e := audio.Duration(path)
		if e != nil {
			return e
		}
		if e = ctx.Err(); e != nil {
			return e
		}
		_, semantic := os.Stat(path + engine.SemanticSuffix)
		g := schema.Generation{ID: newID, Title: source.Title, FileName: file, CreatedAt: time.Now().UTC(), Duration: duration, Settings: settings, Seed: &value,
			ReplayOf: id, Semantic: semantic == nil, Check: w.checkAudio(path, projectKind(settings), newID)}
		if e = w.Store.Update(func(s *schema.State) { s.History = append([]schema.Generation{g}, s.History...) }, true); e != nil {
			return e
		}
		keep = true
		diag.Log(w.Store.Root, "generation.replayed", "project_id", settings.ID, "source_id", id, "generation_id", newID, "steps", steps)
		return nil
	}, "", settings.ID)
	return e
}
