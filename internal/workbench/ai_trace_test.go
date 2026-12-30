package workbench

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
	"yovoice/internal/msg"
)

// fakeTraceEngine 模拟本机的 Trace Engine：token 决定每次询问的回复，并把端口写进隔离的配置目录。
func fakeTraceEngine(t *testing.T, token http.HandlerFunc) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /oauth/device_authorization", func(rw http.ResponseWriter, r *http.Request) {
		var in map[string]string
		_ = json.NewDecoder(r.Body).Decode(&in)
		if in["client_name"] != traceAppName {
			rw.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = rw.Write([]byte(`{"device_code":"device","user_code":"TULIP-42","expires_in":60,"interval":1}`))
	})
	mux.HandleFunc("POST /oauth/token", token)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	writeTracePort(t, server.Listener.Addr().(*net.TCPAddr).Port)
	return server
}

func isolateTraceConfig(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	dir, err := os.UserConfigDir()
	must(t, err)
	return filepath.Join(dir, "TraceEngine")
}

func writeTracePort(t *testing.T, port int) {
	t.Helper()
	dir := isolateTraceConfig(t)
	must(t, os.MkdirAll(dir, 0700))
	must(t, os.WriteFile(filepath.Join(dir, "gateway.json"), []byte(`{"port":`+strconv.Itoa(port)+`}`), 0600))
}

func traceError(rw http.ResponseWriter, code string) {
	rw.WriteHeader(http.StatusBadRequest)
	_, _ = rw.Write([]byte(`{"error":"` + code + `"}`))
}

func traceToken(rw http.ResponseWriter, baseURL string) {
	_, _ = rw.Write([]byte(`{"access_token":"trace-key-0001","base_url":"` + baseURL + `"}`))
}

func hasCode(err error, code msg.Code) bool {
	var ce *msg.CallError
	return errors.As(err, &ce) && ce.Code == code
}

// 批准前保持等待；批准后添加服务、保存密钥并设为当前服务，再次连接更新同一个服务。
func TestConnectTraceEngine(t *testing.T) {
	var polls atomic.Int32
	fakeTraceEngine(t, func(rw http.ResponseWriter, _ *http.Request) {
		if polls.Add(1) == 1 {
			traceError(rw, "authorization_pending")
			return
		}
		traceToken(rw, "http://127.0.0.1:47931/v1")
	})
	w, err := New(t.TempDir())
	must(t, err)
	defer w.Close()
	other := "sk-other-provider-key"
	_, err = w.SaveAIProvider(AIProviderInput{Preset: "deepseek", Key: &other, Model: "deepseek-chat"})
	must(t, err)

	code, err := w.ConnectTraceEngine(context.Background(), "a")
	must(t, err)
	if code != "TULIP-42" {
		t.Fatalf("应返回需要核对的代码：%q", code)
	}
	p, err := w.PollTraceEngine(context.Background(), "a")
	must(t, err)
	if p != nil || len(w.Store.Read().AIProviders) != 1 {
		t.Fatal("批准前不应添加服务")
	}
	// 刚批准时先不保存，页面再问一次才保存。
	p, err = w.PollTraceEngine(context.Background(), "a")
	must(t, err)
	if p != nil || len(w.Store.Read().AIProviders) != 1 {
		t.Fatal("页面确认前不应保存")
	}
	p, err = w.PollTraceEngine(context.Background(), "a")
	must(t, err)
	s := w.Store.Read()
	if p == nil || len(s.AIProviders) != 2 || s.AIProviderID != p.ID || p.BaseURL != "http://127.0.0.1:47931/v1" || p.Model != traceModel {
		t.Fatalf("Trace Engine 应成为当前服务：%+v", s.AIProviders)
	}
	if _, c, _ := w.aiConfig(""); c.Key != "trace-key-0001" {
		t.Fatal("密钥应保存到私有设置")
	}

	must(t, w.UseAIProvider(p.ID, "my-model"))
	_, err = w.ConnectTraceEngine(context.Background(), "a")
	must(t, err)
	_, err = w.PollTraceEngine(context.Background(), "a")
	must(t, err)
	again, err := w.PollTraceEngine(context.Background(), "a")
	must(t, err)
	if again == nil || again.ID != p.ID || again.Model != "my-model" || len(w.Store.Read().AIProviders) != 2 {
		t.Fatalf("再次连接应更新原来的服务：%+v", again)
	}
}

// 拒绝、过期和指向别处的地址都不保存。
func TestConnectTraceEngineRefusals(t *testing.T) {
	cases := map[string]struct {
		reply http.HandlerFunc
		code  msg.Code
	}{
		"拒绝":    {func(rw http.ResponseWriter, _ *http.Request) { traceError(rw, "access_denied") }, msg.ErrTraceDenied},
		"过期":    {func(rw http.ResponseWriter, _ *http.Request) { traceError(rw, "expired_token") }, msg.ErrTraceExpired},
		"未知错误":  {func(rw http.ResponseWriter, _ *http.Request) { traceError(rw, "server_error") }, msg.ErrTraceFailed},
		"局域网地址": {func(rw http.ResponseWriter, _ *http.Request) { traceToken(rw, "http://192.168.1.20:47631/v1") }, msg.ErrTraceFailed},
		"伪装地址":  {func(rw http.ResponseWriter, _ *http.Request) { traceToken(rw, "http://127.0.0.1@example.com/v1") }, msg.ErrTraceFailed},
		"HTTPS": {func(rw http.ResponseWriter, _ *http.Request) { traceToken(rw, "https://127.0.0.1:47631/v1") }, msg.ErrTraceFailed},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			fakeTraceEngine(t, c.reply)
			w, err := New(t.TempDir())
			must(t, err)
			defer w.Close()
			_, err = w.ConnectTraceEngine(context.Background(), "a")
			must(t, err)
			if _, err = w.PollTraceEngine(context.Background(), "a"); !hasCode(err, c.code) {
				t.Fatalf("错误应为 %s：%v", c.code, err)
			}
			if len(w.Store.Read().AIProviders) != 0 {
				t.Fatal("不应添加服务")
			}
		})
	}
}

// 重定向不跟随：密钥请求不会离开 Trace Engine 的端口。
func TestConnectTraceEngineIgnoresRedirect(t *testing.T) {
	var followed atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		followed.Store(true)
		traceToken(rw, "http://127.0.0.1:47631/v1")
	}))
	defer target.Close()
	fakeTraceEngine(t, func(rw http.ResponseWriter, r *http.Request) {
		http.Redirect(rw, r, target.URL, http.StatusTemporaryRedirect)
	})
	w, err := New(t.TempDir())
	must(t, err)
	defer w.Close()
	_, err = w.ConnectTraceEngine(context.Background(), "a")
	must(t, err)
	if _, err = w.PollTraceEngine(context.Background(), "a"); !hasCode(err, msg.ErrTraceFailed) || followed.Load() {
		t.Fatalf("不应跟随重定向：%v", err)
	}
}

// 等待中取消：正在进行的询问立即结束，之后批准也不保存。
func TestCancelTraceEngineWhileWaiting(t *testing.T) {
	asked, release := make(chan struct{}), make(chan struct{})
	fakeTraceEngine(t, func(rw http.ResponseWriter, _ *http.Request) {
		close(asked)
		<-release
		traceToken(rw, "http://127.0.0.1:47631/v1")
	})
	w, err := New(t.TempDir())
	must(t, err)
	defer w.Close()
	_, err = w.ConnectTraceEngine(context.Background(), "a")
	must(t, err)
	result := make(chan error, 1)
	go func() {
		_, err := w.PollTraceEngine(context.Background(), "a")
		result <- err
	}()
	<-asked
	w.CancelTraceEngine("a")
	err = <-result
	close(release)
	if !errors.Is(err, context.Canceled) || len(w.Store.Read().AIProviders) != 0 {
		t.Fatalf("取消后不应保存：%v", err)
	}
	if _, err = w.PollTraceEngine(context.Background(), "a"); !errors.Is(err, context.Canceled) {
		t.Fatalf("取消后不应继续询问：%v", err)
	}
}

// 没有运行时先打开 Trace Engine，等待期间可以取消；打不开时说明原因。
func TestConnectTraceEngineNotRunning(t *testing.T) {
	isolateTraceConfig(t)
	old := openTraceEngine
	defer func() { openTraceEngine = old }()
	w, err := New(t.TempDir())
	must(t, err)
	defer w.Close()

	openTraceEngine = func() error { return errors.New("no handler") }
	if _, err = w.ConnectTraceEngine(context.Background(), "a"); !hasCode(err, msg.ErrTraceNotRunning) {
		t.Fatalf("应提示没有运行：%v", err)
	}

	opened := make(chan struct{})
	openTraceEngine = func() error { close(opened); return nil }
	result := make(chan error, 1)
	go func() {
		_, err := w.ConnectTraceEngine(context.Background(), "a")
		result <- err
	}()
	<-opened
	w.CancelTraceEngine("a")
	select {
	case err = <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("应返回已取消：%v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("取消后应立即结束等待")
	}

	// 已取消的请求不再打开 Trace Engine。
	openTraceEngine = func() error { t.Error("不应打开 Trace Engine"); return nil }
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	session := &traceSession{ctx: ctx, cancel: cancel}
	if _, err = session.findPort(); !errors.Is(err, context.Canceled) {
		t.Fatalf("应返回已取消：%v", err)
	}
}

// 等待时关闭或刷新窗口：页面来不及取消，正在进行的询问随后得到批准，也不保存。
func TestTraceEngineForgetsClosedWindow(t *testing.T) {
	old := tracePollWait
	tracePollWait = 200 * time.Millisecond
	defer func() { tracePollWait = old }()
	fakeTraceEngine(t, func(rw http.ResponseWriter, _ *http.Request) { traceToken(rw, "http://127.0.0.1:47631/v1") })
	w, err := New(t.TempDir())
	must(t, err)
	defer w.Close()
	_, err = w.ConnectTraceEngine(context.Background(), "a")
	must(t, err)
	p, err := w.PollTraceEngine(context.Background(), "a")
	must(t, err)
	time.Sleep(500 * time.Millisecond)
	if p != nil || len(w.Store.Read().AIProviders) != 0 {
		t.Fatal("页面已关闭，不应保存")
	}
	if _, err = w.PollTraceEngine(context.Background(), "a"); !errors.Is(err, context.Canceled) {
		t.Fatalf("放弃后不应再保存：%v", err)
	}
}

// 旧窗口迟到的取消和询问不影响新的连接；宿主关闭窗口时不带编号，结束当前连接。
func TestTraceEngineAttemptsAreSeparate(t *testing.T) {
	fakeTraceEngine(t, func(rw http.ResponseWriter, _ *http.Request) { traceToken(rw, "http://127.0.0.1:47631/v1") })
	w, err := New(t.TempDir())
	must(t, err)
	defer w.Close()
	for _, id := range []string{"old", "new"} {
		_, err = w.ConnectTraceEngine(context.Background(), id)
		must(t, err)
	}
	w.CancelTraceEngine("old")
	if _, err = w.PollTraceEngine(context.Background(), "old"); !errors.Is(err, context.Canceled) {
		t.Fatalf("旧连接应已结束：%v", err)
	}
	_, err = w.PollTraceEngine(context.Background(), "new")
	must(t, err)
	p, err := w.PollTraceEngine(context.Background(), "new")
	must(t, err)
	if p == nil {
		t.Fatal("新的连接应正常完成")
	}

	_, err = w.ConnectTraceEngine(context.Background(), "closed")
	must(t, err)
	_, err = w.PollTraceEngine(context.Background(), "closed")
	must(t, err)
	w.CancelTraceEngine("")
	if _, err = w.PollTraceEngine(context.Background(), "closed"); !errors.Is(err, context.Canceled) {
		t.Fatalf("窗口关闭后不应保存：%v", err)
	}
}
