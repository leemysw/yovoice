package llm

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"yovoice/internal/msg"
)

// 每个预设都完整可用；界面经 @internal 别名直接引用同一份 presets.json，不再保留副本。
func TestPresetsValid(t *testing.T) {
	for _, p := range Presets {
		// 经 CLI 调用的订阅没有地址，只能使用 Codex 协议。
		if p.Endpoint == "cli" && (p.Format != FormatCodex || p.BaseURL != "") {
			t.Errorf("CLI 预设 %+v 配置错误", p)
		}
		if p.Key == "" || p.Name == "" || (p.Endpoint != "custom" && p.Endpoint != "cli" && !strings.HasPrefix(p.BaseURL, "http")) {
			t.Errorf("预设 %+v 不完整", p)
		}
	}
}

func TestJoin(t *testing.T) {
	for _, c := range [][3]string{
		{"https://api.openai.com/v1/", "/models", "https://api.openai.com/v1/models"},
		{"https://api.openai.com/v1", "models", "https://api.openai.com/v1/models"},
		{"https://x.test/api/v1/models", "/models", "https://x.test/api/v1/models"},
		{"https://x.test/v1", "https://y.test/list", "https://y.test/list"},
		{"https://x.test/v1", "", "https://x.test/v1"},
	} {
		if got := Join(c[0], c[1]); got != c[2] {
			t.Errorf("Join(%q, %q) = %q, 期望 %q", c[0], c[1], got, c[2])
		}
	}
}

// 三种协议的路径、鉴权头、请求体与回复解析。
func TestCompleteProtocols(t *testing.T) {
	cases := []struct {
		format, path, reply string
		check               func(*http.Request, map[string]any) error
	}{
		{FormatChat, "/v1/chat/completions", `{"choices":[{"message":{"content":"<think>想一想</think>你好"},"finish_reason":"stop"}]}`, func(r *http.Request, body map[string]any) error {
			if r.Header.Get("Authorization") != "Bearer sk-test-key-1234567" || r.Header.Get("x-api-key") != "" {
				return errors.New("chat 鉴权头不对")
			}
			if messages := body["messages"].([]any); len(messages) != 2 || messages[0].(map[string]any)["role"] != "system" || body["max_tokens"] != float64(50) {
				return errors.New("chat 请求体不对")
			}
			return nil
		}},
		{FormatAnthropic, "/v1/messages", `{"content":[{"type":"thinking","thinking":"x"},{"type":"text","text":"你好"}],"stop_reason":"end_turn"}`, func(r *http.Request, body map[string]any) error {
			if r.Header.Get("x-api-key") != "sk-test-key-1234567" || r.Header.Get("anthropic-version") == "" || body["system"] != "sys" {
				return errors.New("anthropic 请求不对")
			}
			return nil
		}},
		{FormatResponses, "/v1/responses", `{"status":"completed","output":[{"content":[{"type":"output_text","text":"你好"}]}]}`, func(r *http.Request, body map[string]any) error {
			if body["instructions"] != "sys" || body["max_output_tokens"] != float64(50) || body["store"] != false {
				return errors.New("responses 请求体不对")
			}
			return nil
		}},
	}
	for _, c := range cases {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body map[string]any
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &body)
			if r.URL.Path != c.path {
				t.Errorf("%s 路径 %s，期望 %s", c.format, r.URL.Path, c.path)
			}
			if e := c.check(r, body); e != nil {
				t.Error(e)
			}
			_, _ = w.Write([]byte(c.reply))
		}))
		base := server.URL + "/v1"
		if c.format == FormatAnthropic {
			base = server.URL
		}
		result, err := Complete(context.Background(), server.Client(), Config{Format: c.format, BaseURL: base, Key: "sk-test-key-1234567", Model: "m"}, Request{System: "sys", Messages: []Message{{Role: "user", Content: "hi"}}, MaxTokens: 50})
		server.Close()
		if err != nil || result.Text != "你好" || result.Truncated {
			t.Errorf("%s: %+v %v", c.format, result, err)
		}
	}
}

// OrcaRouter 免费模型的四种拒绝按 metadata.reason 区分，窗口已满时带回等待秒数。
func TestFreeTierRejections(t *testing.T) {
	cases := []struct {
		status int
		body   string
		code   msg.Code
		params msg.Params
	}{
		{429, `{"error":{"code":"free_rate_limited","metadata":{"reason":"err_free_rate","retry_after_seconds":37}}}`, msg.ErrAIFreeRate, msg.Params{"seconds": 37}},
		{429, `{"error":{"code":"free_rate_limited","metadata":{"reason":"err_free_rate"}}}`, msg.ErrAIFreeBusy, nil},
		{400, `{"error":{"code":"free_rate_limited","type":"invalid_request_error","metadata":{"reason":"err_free_prompt_cap","retryable":false}}}`, msg.ErrAIFreePromptCap, nil},
		{429, `{"error":{"code":"free_rate_limited","metadata":{"reason":"err_free_access_denied","retryable":false}}}`, msg.ErrAIFreeAccess, nil},
		{429, `{"error":{"message":"slow down"}}`, msg.ErrAIRateLimit, nil},
	}
	for _, c := range cases {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(c.status)
			_, _ = w.Write([]byte(c.body))
		}))
		_, err := Complete(context.Background(), server.Client(), Config{Format: FormatChat, BaseURL: server.URL, Key: "k", Model: "orcarouter/free"}, Request{Messages: []Message{{Role: "user", Content: "hi"}}})
		server.Close()
		var ce *msg.CallError
		if !errors.As(err, &ce) || ce.Code != c.code || (c.params != nil && ce.Params["seconds"] != c.params["seconds"]) {
			t.Errorf("%s：%v", c.body, err)
		}
	}
}

// HTTP 状态映射为界面错误码，错误详情中不出现密钥。
func TestErrorsAreClassifiedAndSanitized(t *testing.T) {
	key := "sk-secret-value-123456"
	for status, code := range map[int]msg.Code{401: msg.ErrAIAuth, 403: msg.ErrAIAuth, 429: msg.ErrAIRateLimit, 400: msg.ErrAIResponse, 500: msg.ErrAIResponse} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"error":{"message":"bad key ` + key + ` Bearer ` + key + `"}}`))
		}))
		_, err := Complete(context.Background(), server.Client(), Config{Format: FormatChat, BaseURL: server.URL, Key: key, Model: "m"}, Request{Messages: []Message{{Role: "user", Content: "hi"}}})
		server.Close()
		var ce *msg.CallError
		if !errors.As(err, &ce) || ce.Code != code {
			t.Errorf("%d: %v", status, err)
			continue
		}
		if raw, _ := json.Marshal(ce.Params); strings.Contains(string(raw), key) {
			t.Errorf("%d 错误详情泄露密钥：%s", status, raw)
		}
	}
	_, err := Complete(context.Background(), http.DefaultClient, Config{Format: FormatChat, BaseURL: "http://127.0.0.1:1", Model: "m"}, Request{Messages: []Message{{Role: "user", Content: "hi"}}})
	var ce *msg.CallError
	if !errors.As(err, &ce) || ce.Code != msg.ErrAINetwork {
		t.Fatal("连接失败应返回 aiNetwork", err)
	}
}

func TestTruncatedAndModels(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"data":[{"id":"b"},{"id":"a"},{"id":"a"},{"name":"c"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"x\":"},"finish_reason":"length"}]}`))
	}))
	defer server.Close()
	c := Config{Format: FormatChat, BaseURL: server.URL, ModelsPath: "/models", Model: "m"}
	result, err := Complete(context.Background(), server.Client(), c, Request{Messages: []Message{{Role: "user", Content: "hi"}}})
	if err != nil || !result.Truncated {
		t.Fatal("应标记截断", result, err)
	}
	models, err := Models(context.Background(), server.Client(), c)
	if err != nil || strings.Join(models, ",") != "a,b,c" {
		t.Fatal(models, err)
	}
	c.ModelsPath = ""
	if _, err = Models(context.Background(), server.Client(), c); err == nil {
		t.Fatal("没有模型列表路径时应报错")
	}
}

type modelListTransport func(*http.Request) (*http.Response, error)

func (f modelListTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

// 同名目录字段可能在其他网关中有不同含义，专用规则只能影响 Infron。
func TestInfronChatModels(t *testing.T) {
	p, ok := LookupPreset("infron")
	if !ok || p.Format != FormatChat || p.Endpoint != "fixed" {
		t.Fatal("缺少 Infron 聊天预设")
	}
	c := Config{Format: p.Format, BaseURL: p.BaseURL, ModelsPath: p.ModelsPath, Key: "test"}
	client := &http.Client{Transport: modelListTransport(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer test" {
			t.Fatal("请求方法或鉴权不对")
		}
		var body string
		switch r.URL.String() {
		case "https://llm.onerouter.pro/v1/models":
			body = `{"data":[
				{"id":"openai/gpt-4o-mini","category_type":"LLM","supported_endpoint_types":["responses","openai"]},
				{"id":"video","category_type":"Text to Video","supported_endpoint_types":["openai"]},
				{"id":"hidden","category_type":"LLM","supported_endpoint_types":["openai"],"is_display_only":true},
				{"id":"old","category_type":"LLM","supported_endpoint_types":["openai"],"deprecated":true},
				{"id":"other","category_type":"LLM","supported_endpoint_types":["responses"]},
				{"id":"no-endpoint","category_type":"LLM"}
			]}`
		case "https://other.test/v1/models":
			body = `{"data":[{"id":"plain","deprecated":"unknown"}]}`
		default:
			t.Fatalf("未预期的模型目录地址 %v", r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	for _, tc := range []struct{ base, want string }{
		{p.BaseURL, "openai/gpt-4o-mini"},
		{"https://other.test/v1", "plain"},
	} {
		c.BaseURL = tc.base
		ids, err := Models(context.Background(), client, c)
		if err != nil || len(ids) != 1 || ids[0] != tc.want {
			t.Fatal(tc.base, ids, err)
		}
	}
}

// 网关给模型标了可用接口时（如 OpenCode），只列出当前协议能调用的模型；没标的照常列出。
func TestModelsFilterByAPI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[
			{"id":"glm","api":{"chat-completions":{"base_url":"x"}}},
			{"id":"claude","api":{"messages":{"base_url":"x"}}},
			{"id":"gpt","api":{"responses":{"base_url":"x"}}},
			{"id":"plain"}]}`))
	}))
	defer server.Close()
	for format, want := range map[string]string{FormatChat: "glm,plain", FormatAnthropic: "claude,plain", FormatResponses: "gpt,plain"} {
		models, err := Models(context.Background(), server.Client(), Config{Format: format, BaseURL: server.URL, ModelsPath: "/models"})
		if err != nil || strings.Join(models, ",") != want {
			t.Fatal(format, models, err)
		}
	}
}

func TestMaskAndExtract(t *testing.T) {
	if Mask("sk-abcdefghijklmnop") != "sk-a••••••••mnop" || Mask("short") != "•••••" || Mask("") != "" {
		t.Fatal(Mask("sk-abcdefghijklmnop"))
	}
	if ExtractJSON("好的：\n```json\n{\"a\":{\"b\":1}}\n```") != `{"a":{"b":1}}` || ExtractJSON("没有") != "" {
		t.Fatal("ExtractJSON")
	}
}

// 带图片的消息按各协议的多段内容格式发出。
func TestWireMessagesImage(t *testing.T) {
	m := []Message{{Role: "user", Content: "describe", Image: &Image{MediaType: "image/png", Data: []byte{1, 2}}}}
	for format, want := range map[string]string{
		FormatChat:      `[{"content":[{"text":"describe","type":"text"},{"image_url":{"url":"data:image/png;base64,AQI="},"type":"image_url"}],"role":"user"}]`,
		FormatAnthropic: `[{"content":[{"source":{"data":"AQI=","media_type":"image/png","type":"base64"},"type":"image"},{"text":"describe","type":"text"}],"role":"user"}]`,
		FormatResponses: `[{"content":[{"text":"describe","type":"input_text"},{"image_url":"data:image/png;base64,AQI=","type":"input_image"}],"role":"user"}]`,
	} {
		b, _ := json.Marshal(wireMessages(format, m))
		if string(b) != want {
			t.Fatalf("%s: %s", format, b)
		}
	}
	if b, _ := json.Marshal(wireMessages(FormatChat, []Message{{Role: "user", Content: "hi"}})); string(b) != `[{"role":"user","content":"hi"}]` {
		t.Fatalf("纯文本消息格式变了：%s", b)
	}
}
