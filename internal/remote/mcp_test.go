package remote

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"yovoice/internal/catalog"
	"yovoice/internal/schema"
	"yovoice/internal/testkit"
	"yovoice/internal/workbench"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// 使用真实 MCP 客户端验证协议协商、工具发现、上传、推理及认证下载。
func TestMCPRemoteWorkflow(t *testing.T) {
	wb, err := workbench.New(t.TempDir())
	must(t, err)
	defer wb.Close()
	token := strings.Repeat("m", 32)
	api := &API{Workbench: wb, Token: token}
	server := httptest.NewServer(api)
	defer server.Close()
	denied, err := http.Post(server.URL+"/mcp", "application/json", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`))
	must(t, err)
	denied.Body.Close()
	if denied.StatusCode != 401 {
		t.Fatal(denied.StatusCode)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	httpClient := &http.Client{Transport: tokenTransport{token: token}}
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: server.URL + "/mcp", HTTPClient: httpClient, DisableStandaloneSSE: true}, nil)
	must(t, err)
	defer session.Close()
	tools, err := session.ListTools(ctx, nil)
	must(t, err)
	if len(tools.Tools) != 11 {
		t.Fatal(len(tools.Tools))
	}
	call := func(name string, args any) *mcp.CallToolResult {
		t.Helper()
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		must(t, err)
		if result.IsError {
			t.Fatalf("%s: %+v", name, result.Content)
		}
		return result
	}
	for _, name := range []string{"status", "list_models", "list_voices"} {
		call(name, map[string]any{})
	}
	uploaded := call("upload_voice", map[string]any{"audio": base64.StdEncoding.EncodeToString(wav()), "name": "MCP 音色"})
	b, err := json.Marshal(uploaded.StructuredContent)
	must(t, err)
	var voice schema.Voice
	must(t, json.Unmarshal(b, &voice))
	executable, err := os.Executable()
	must(t, err)
	model := filepath.Join(wb.Store.Root, "models", "fake.gguf")
	must(t, os.WriteFile(model, []byte("test"), 0600))
	must(t, wb.Store.Update(func(s *schema.State) {
		s.Models = []schema.InstalledModel{{ID: "index-2.5-q8", Path: model}}
		s.RuntimePath = &executable
		s.RuntimeBackend = ptr("cpu")
		s.RuntimeVersion = ptr(catalog.EngineVersion)
		s.Preferences.Backend = "cpu"
	}, true))
	generated := call("generate", map[string]any{"text": "通过 MCP 生成", "settings": map[string]any{"voiceId": voice.ID}})
	b, err = json.Marshal(generated.StructuredContent)
	must(t, err)
	var output struct {
		DownloadPath string `json:"downloadPath"`
	}
	must(t, json.Unmarshal(b, &output))
	response, err := httpClient.Get(server.URL + output.DownloadPath)
	must(t, err)
	audio, err := io.ReadAll(response.Body)
	response.Body.Close()
	must(t, err)
	if response.StatusCode != 200 || !bytes.Equal(audio, wav()) {
		t.Fatal("音频下载不正确", response.StatusCode)
	}
	response, err = http.Get(server.URL + output.DownloadPath)
	must(t, err)
	response.Body.Close()
	if response.StatusCode != 401 {
		t.Fatal("音频绕过认证")
	}

	// Agent 通过 render_score 提交乐谱，渲染结果与语音一样经认证下载。
	font := filepath.Join(wb.Store.Root, "models", "test.sf2")
	must(t, os.WriteFile(font, testkit.SoundFont(), 0600))
	must(t, wb.Store.Update(func(s *schema.State) {
		s.Models = append(s.Models, schema.InstalledModel{ID: "musescore-general-sf2", Path: font})
	}, true))
	rendered := call("render_score", map[string]any{"title": "片头", "score": map[string]any{"tempo": 120, "timeSignature": []int{4, 4}, "tracks": []any{
		map[string]any{"id": "piano", "name": "钢琴", "role": "piano", "program": 0, "notes": []any{map[string]any{"bar": 1, "beat": 1, "pitch": 60, "length": 4, "velocity": 90}}},
	}}})
	b, err = json.Marshal(rendered.StructuredContent)
	must(t, err)
	var score struct {
		Duration     float64 `json:"duration"`
		DownloadPath string  `json:"downloadPath"`
	}
	must(t, json.Unmarshal(b, &score))
	response, err = httpClient.Get(server.URL + score.DownloadPath)
	must(t, err)
	response.Body.Close()
	if response.StatusCode != 200 || score.Duration < 3.9 || score.Duration > 4.1 {
		t.Fatal(response.StatusCode, score.Duration)
	}

	// 两代协议均使用短请求提交和轮询，任务不依赖 MCP 会话存活。
	for _, protocol := range []string{"2025-03-26", "2026-07-28"} {
		id := schema.NewID()
		rawCall := func(name string, args any) *mcp.CallToolResult {
			t.Helper()
			data, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": name, "arguments": args, "_meta": map[string]any{"io.modelcontextprotocol/protocolVersion": protocol, "io.modelcontextprotocol/clientCapabilities": map[string]any{}, "io.modelcontextprotocol/clientInfo": map[string]any{"name": "test", "version": "1"}}}})
			must(t, err)
			requestCtx, disconnect := context.WithCancel(ctx)
			defer disconnect()
			req, err := http.NewRequestWithContext(requestCtx, "POST", server.URL+"/mcp", bytes.NewReader(data))
			must(t, err)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json, text/event-stream")
			req.Header.Set("MCP-Protocol-Version", protocol)
			req.Header.Set("Mcp-Method", "tools/call")
			req.Header.Set("Mcp-Name", name)
			res, err := httpClient.Do(req)
			must(t, err)
			defer res.Body.Close()
			var envelope struct {
				Result *mcp.CallToolResult
				Error  any
			}
			must(t, json.NewDecoder(res.Body).Decode(&envelope))
			if envelope.Result == nil || envelope.Result.IsError {
				t.Fatalf("%s: %+v", protocol, envelope)
			}
			return envelope.Result
		}
		args := map[string]any{"requestId": id, "text": "等待取消", "settings": map[string]any{"voiceId": voice.ID}}
		rawCall("submit_generation", args)
		rawCall("submit_generation", args)
		rawCall("cancel_generation", map[string]any{"requestId": id})
		deadline := time.Now().Add(5 * time.Second)
		for {
			result := rawCall("get_generation", map[string]any{"requestId": id})
			data, err := json.Marshal(result.StructuredContent)
			must(t, err)
			var job GenerationJob
			must(t, json.Unmarshal(data, &job))
			if job.Status == "cancelled" {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("任务取消未完成: %+v", job)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	// 两种协议共用同一把锁，不能绕过 HTTP 的并发限制。
	api.busy.Lock()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "generate", Arguments: map[string]any{"text": "busy"}})
	api.busy.Unlock()
	must(t, err)
	if !result.IsError {
		t.Fatal("繁忙调用未拒绝")
	}
	result, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "generate", Arguments: map[string]any{"text": "invalid", "settings": map[string]any{"path": "/etc/passwd"}}})
	must(t, err)
	if !result.IsError {
		t.Fatal("未知路径参数未拒绝")
	}
	// 音色库只接受目录里的 SoundFont，不能借渲染加载语音模型。
	result, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "render_score", Arguments: map[string]any{"soundFont": "kokoro-82m-q8", "score": map[string]any{"tempo": 120, "timeSignature": []int{4, 4}, "tracks": []any{}}}})
	must(t, err)
	if !result.IsError {
		t.Fatal("非音色库模型未拒绝")
	}
}

// 外部 Agent 新建的角色保存模型与声音描述，不需要上传音频；列出的 settings 可以直接拿去生成。
func TestMCPCharacters(t *testing.T) {
	wb, err := workbench.New(t.TempDir())
	must(t, err)
	defer wb.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	serverSide, clientSide := mcp.NewInMemoryTransports()
	go func() { _ = (&API{Workbench: wb}).RunMCP(ctx, serverSide) }()
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, clientSide, nil)
	must(t, err)
	defer session.Close()
	call := func(name string, args, out any) string {
		t.Helper()
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		must(t, err)
		if result.IsError {
			text, _ := json.Marshal(result.Content)
			return string(text)
		}
		b, err := json.Marshal(result.StructuredContent)
		must(t, err)
		must(t, json.Unmarshal(b, out))
		return ""
	}
	executable, err := os.Executable()
	must(t, err)
	model := filepath.Join(wb.Store.Root, "models", "fake.gguf")
	must(t, os.WriteFile(model, []byte("test"), 0600))
	const design = "qwen3-tts-voicedesign-q8"
	must(t, wb.Store.Update(func(s *schema.State) {
		s.Models = []schema.InstalledModel{{ID: "index-2.5-q8", Path: model}, {ID: design, Path: model}}
		s.RuntimePath = &executable
		s.RuntimeBackend = ptr("cpu")
		s.RuntimeVersion = ptr(catalog.EngineVersion)
		s.Preferences.Backend = "cpu"
	}, true))

	var saved schema.Character
	if e := call("save_character", map[string]any{"name": "夜间旁白", "settings": map[string]any{"modelId": design, "voiceDescription": "低沉温和的中年男声"}}, &saved); e != "" {
		t.Fatal(e)
	}
	state := wb.Store.Read()
	if len(state.Characters) != 1 || len(state.Voices) != 0 {
		t.Fatalf("应只新建一个角色：%+v", state.Characters)
	}
	if c := state.Characters[0]; c.ID != saved.ID || c.Name != "夜间旁白" || c.Settings.ModelID != design || c.Settings.VoiceDescription != "低沉温和的中年男声" {
		t.Fatalf("角色没有保存模型与声音描述：%+v", c)
	}

	// 修改只动给出的项。
	if e := call("save_character", map[string]any{"id": saved.ID, "settings": map[string]any{"seed": 7}}, &saved); e != "" {
		t.Fatal(e)
	}
	var listed struct {
		Characters []struct {
			ID       string         `json:"id"`
			Settings map[string]any `json:"settings"`
		} `json:"characters"`
	}
	if e := call("list_characters", map[string]any{}, &listed); e != "" {
		t.Fatal(e)
	}
	if len(listed.Characters) != 1 || listed.Characters[0].Settings["voiceDescription"] != "低沉温和的中年男声" || listed.Characters[0].Settings["seed"] != 7.0 {
		t.Fatalf("修改后的角色不正确：%+v", listed)
	}

	// 用角色的 settings 生成，再把这次生成存成另一个角色。
	var generated struct {
		ID string `json:"id"`
	}
	if e := call("generate", map[string]any{"text": "晚上好。", "settings": listed.Characters[0].Settings}, &generated); e != "" {
		t.Fatal(e)
	}
	var copied schema.Character
	if e := call("save_character", map[string]any{"name": "来自生成", "fromGeneration": generated.ID}, &copied); e != "" {
		t.Fatal(e)
	}
	if copied.ID == saved.ID || copied.DemoText != "晚上好。" || copied.Settings.ModelID != design || copied.Settings.VoiceDescription != "低沉温和的中年男声" {
		t.Fatalf("角色应沿用生成时的声音设置：%+v", copied)
	}

	for name, args := range map[string]map[string]any{
		"缺少名称":  {"settings": map[string]any{"modelId": design, "voiceDescription": "女声"}},
		"缺少模型":  {"name": "甲", "settings": map[string]any{"voiceDescription": "女声"}},
		"模型未安装": {"name": "甲", "settings": map[string]any{"modelId": "omnivoice-q8"}},
		"生成不存在": {"name": "甲", "fromGeneration": schema.NewID()},
		"角色不存在": {"id": schema.NewID(), "name": "甲"},
		"未知参数":  {"name": "甲", "settings": map[string]any{"modelId": design, "path": "/etc/passwd"}},
	} {
		e := call("save_character", args, &struct{}{})
		if e == "" {
			t.Errorf("%s 应被拒绝", name)
		}
		// propose_action 只有内置助手有，不能出现在给外部客户端的提示里。
		if strings.Contains(e, "propose_action") {
			t.Errorf("%s 的提示提到了外部没有的工具：%s", name, e)
		}
	}
	if n := len(wb.Store.Read().Characters); n != 2 {
		t.Fatalf("被拒绝的请求不应留下角色：%d", n)
	}
}

type tokenTransport struct{ token string }

func (t tokenTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+t.token)
	return http.DefaultTransport.RoundTrip(r)
}

// stdio 模式：参考音频按本机路径导入，生成与异步任务都直接返回 WAV 路径；远程模式拒绝路径。
func TestMCPLocalPaths(t *testing.T) {
	wb, err := workbench.New(t.TempDir())
	must(t, err)
	defer wb.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	connect := func(api *API) *mcp.ClientSession {
		t.Helper()
		serverSide, clientSide := mcp.NewInMemoryTransports()
		go func() { _ = api.RunMCP(ctx, serverSide) }()
		session, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, clientSide, nil)
		must(t, err)
		t.Cleanup(func() { session.Close() })
		return session
	}
	reference := filepath.Join(t.TempDir(), "参考.wav")
	must(t, os.WriteFile(reference, wav(), 0600))

	remoteSession := connect(&API{Workbench: wb})
	result, err := remoteSession.CallTool(ctx, &mcp.CallToolParams{Name: "upload_voice", Arguments: map[string]any{"path": reference}})
	must(t, err)
	if !result.IsError {
		t.Fatal("远程模式读取了本机路径")
	}

	session := connect(&API{Workbench: wb, Local: true})
	call := func(name string, args any, out any) {
		t.Helper()
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		must(t, err)
		if result.IsError {
			t.Fatalf("%s: %+v", name, result.Content)
		}
		b, err := json.Marshal(result.StructuredContent)
		must(t, err)
		must(t, json.Unmarshal(b, out))
	}
	var voice schema.Voice
	call("upload_voice", map[string]any{"path": reference, "name": "旁白"}, &voice)
	if voice.ID == "" || voice.Name != "旁白" {
		t.Fatalf("导入音色异常：%+v", voice)
	}
	executable, err := os.Executable()
	must(t, err)
	model := filepath.Join(wb.Store.Root, "models", "fake.gguf")
	must(t, os.WriteFile(model, []byte("test"), 0600))
	must(t, wb.Store.Update(func(s *schema.State) {
		s.Models = []schema.InstalledModel{{ID: "index-2.5-q8", Path: model}}
		s.RuntimePath = &executable
		s.RuntimeBackend = ptr("cpu")
		s.RuntimeVersion = ptr(catalog.EngineVersion)
		s.Preferences.Backend = "cpu"
	}, true))
	var output struct {
		Path         string `json:"path"`
		DownloadPath string `json:"downloadPath"`
	}
	call("generate", map[string]any{"text": "本机生成", "settings": map[string]any{"voiceId": voice.ID}}, &output)
	if audio, err := os.ReadFile(output.Path); err != nil || !bytes.Equal(audio, wav()) || output.DownloadPath != "" {
		t.Fatalf("本机路径不正确：%+v %v", output, err)
	}
	id := schema.NewID()
	var job GenerationJob
	call("submit_generation", map[string]any{"requestId": id, "text": "异步生成", "settings": map[string]any{"voiceId": voice.ID}}, &job)
	for job.Status == "running" {
		time.Sleep(20 * time.Millisecond)
		call("get_generation", map[string]any{"requestId": id}, &job)
	}
	if _, err := os.Stat(job.Path); job.Status != "completed" || err != nil || job.DownloadPath != "" {
		t.Fatalf("异步任务路径不正确：%+v %v", job, err)
	}
}
