package engine

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"maps"
	"os"
	"strings"
	"yovoice/internal/audio"
	"yovoice/internal/catalog"
	"yovoice/internal/msg"
	"yovoice/internal/schema"
)

// 精确复现：YuE2 先由 AR 阶段写出语义 token（作曲、编曲、唱法都在里面），再由 NAR 阶段渲染成声音。
// 每次生成时让内核一并导出语义 token，和这次实际发出的请求一起存成旁注文件；
// 复现时把整串 token 作为前缀交回内核，AR 不再采样，只用新的种子和步数重新渲染音色。

// SemanticSuffix 是旁注文件相对输出音频的后缀。
const SemanticSuffix = ".semantic.json"

// semanticTake 是旁注文件的内容。
type semanticTake struct {
	// Request 是这次发给内核的请求（text 与 options），自己规划的谱已补进 options.abc。
	Request map[string]any `json:"request"`
	// Semantic 是内核导出的语义 token。
	Semantic []int `json:"semantic"`
}

// semanticCodes 取出内核导出的语义 token；没有导出时返回 nil。
func (r taskResult) semanticCodes() []int {
	for _, a := range r.Artifacts {
		if a.ID != "semantic" {
			continue
		}
		b, err := base64.StdEncoding.DecodeString(a.Payload)
		if err != nil {
			return nil
		}
		var codes []int
		if json.Unmarshal(b, &codes) != nil || len(codes) == 0 {
			return nil
		}
		return codes
	}
	return nil
}

// writeSemantic 把这次的请求和语义 token 写到 output 旁边；内核没导出时不写。
// 旁注只服务于之后的复现，写失败不影响这一版音频。
func writeSemantic(output string, payload map[string]any, codes []int, score string) {
	if codes == nil {
		return
	}
	request := maps.Clone(payload["request"].(map[string]any))
	options := maps.Clone(request["options"].(map[string]any))
	for _, key := range []string{"export_semantic", "semantic_prefix", "semantic_prefix_file", "semantic_max_tokens", "stop_after"} {
		delete(options, key)
	}
	// 走谱的路线复现时必须带谱：自己规划的那份谱补进请求，复现时上下文和原版一致。
	if _, given := options["abc"]; !given && options["cot"] != "off" && strings.TrimSpace(score) != "" {
		options["abc"] = score
	}
	request["options"] = options
	b, err := json.Marshal(semanticTake{Request: request, Semantic: codes})
	if err != nil {
		return
	}
	_ = os.WriteFile(output+SemanticSuffix, b, 0600)
}

// Replay 按 sidecar 里存下的语义 token 重新渲染一版写入 output：作曲与唱法不变，只换 NAR 的种子和步数（steps 为 0 时用原设置）。
// d 是原版本的设置，用来加载同一组风格包，AR 风格包也会影响渲染时的条件。
func (e *Engine) Replay(ctx context.Context, executable string, m schema.InstalledModel, backend string, performanceFirst bool, d schema.Draft, sidecar string, seed, steps int, output string, progress func(msg.Code, msg.Params)) (err error) {
	b, err := os.ReadFile(sidecar)
	if err != nil {
		return msg.Err(msg.ErrReplaySource, nil)
	}
	var take semanticTake
	if json.Unmarshal(b, &take) != nil || len(take.Semantic) == 0 || take.Request == nil {
		return msg.Err(msg.ErrReplaySource, nil)
	}
	options, _ := take.Request["options"].(map[string]any)
	if options == nil {
		return msg.Err(msg.ErrReplaySource, nil)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	defer func() {
		if err != nil {
			e.stop()
		}
		_ = os.Remove(output + ".part")
	}()
	definition, err := catalog.Lookup(m.ID)
	if err != nil {
		return err
	}
	if definition.Family != "yue2" {
		return msg.Err(msg.ErrModelUnsupported, nil)
	}
	if definition, err = withAdapters(e.root, d, definition); err != nil {
		return err
	}
	if err = e.start(ctx, executable, m.Path, definition, backend, performanceFirst, 0, progress, d.Runtime); err != nil {
		return err
	}
	prefix, err := json.Marshal(take.Semantic)
	if err != nil {
		return err
	}
	// 前缀和上限等长：内核跳过 AR 采样，整串 token 原样交给 NAR。
	options["semantic_prefix"] = string(prefix)
	options["semantic_max_tokens"] = len(take.Semantic)
	options["seed"] = seed
	if steps > 0 {
		options["num_inference_steps"] = steps
	}
	options["export_semantic"] = true
	payload := map[string]any{"model": "index", "request": take.Request}
	progress(msg.ActivitySynthesizing, nil)
	result, err := e.run(ctx, payload)
	if err != nil {
		return err
	}
	if result.Audio == "" {
		return msg.Err(msg.ErrEngineNoAudio, nil)
	}
	progress(msg.ActivitySavingAudio, nil)
	wav, err := base64.StdEncoding.DecodeString(result.Audio)
	if err != nil {
		return err
	}
	if err = os.WriteFile(output+".part", wav, 0600); err != nil {
		return err
	}
	if _, err = audio.Duration(output + ".part"); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = os.Rename(output+".part", output); err != nil {
		return err
	}
	// 复现出的版本也能再复现：token 就是这次交回的那一串。
	writeSemantic(output, payload, take.Semantic, "")
	return nil
}
