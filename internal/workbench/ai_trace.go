package workbench

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"yovoice/internal/diag"
	"yovoice/internal/msg"
	"yovoice/internal/platform"
	"yovoice/internal/schema"
)

// Trace Engine 一键连接（设备码授权）：本地服务向本机的 Trace Engine 申请密钥，界面显示代码，
// 用户在 Trace Engine 中核对并批准后添加为当前 AI 服务。请求只发往 127.0.0.1，用户无需复制密钥。
const (
	tracePreset  = "trace-engine"
	traceModel   = "default"
	traceAppName = "yovoice"
	traceOpenURL = "traceengine://connect"
	traceGrant   = "urn:ietf:params:oauth:grant-type:device_code"
	// traceStartWait 是打开 Trace Engine 后等待它就绪的时间。
	traceStartWait = 20 * time.Second
)

// tracePollWait 内界面没有继续询问（窗口关闭或页面刷新）就放弃这次连接；测试缩短。
var tracePollWait = 15 * time.Second

// openTraceEngine 打开 Trace Engine；测试替换为桩函数。
var openTraceEngine = func() error { return platform.OpenURL(traceOpenURL) }

// traceClient 只访问本机：不走代理，也不跟随重定向。等待批准时 Trace Engine 每次最多保持请求约 10 秒。
var traceClient = &http.Client{
	Timeout:       30 * time.Second,
	Transport:     &http.Transport{},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// traceSession 是一次等待批准的连接；同一时间只保留一个，取消或被新的连接取代后不再保存任何内容。
type traceSession struct {
	// id 由界面生成，旧页面的询问和取消不影响之后的连接。
	id       string
	mu       sync.Mutex
	idle     *time.Timer
	ctx      context.Context
	cancel   context.CancelFunc
	port     int
	device   string
	interval time.Duration
	next     time.Time
	deadline time.Time
	// 已批准但还没有保存的结果，见 PollTraceEngine。
	baseURL, key string
}

// ConnectTraceEngine 开始一次连接并返回需要核对的代码；Trace Engine 没有运行时先打开它。
func (w *Workbench) ConnectTraceEngine(ctx context.Context, id string) (string, error) {
	session := &traceSession{id: id}
	session.ctx, session.cancel = context.WithCancel(context.Background())
	w.ai.mu.Lock()
	previous := w.ai.trace
	w.ai.trace = session
	w.ai.mu.Unlock()
	if previous != nil {
		previous.cancel()
	}
	// 界面断开时一并结束，返回后由 PollTraceEngine 继续等待。
	stop := context.AfterFunc(ctx, session.cancel)
	defer stop()
	diag.Log(w.Store.Root, "ai.connect_started", "preset", tracePreset)
	code, e := session.begin()
	if e != nil {
		w.endTrace(session)
		return "", e
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	w.awaitPoll(session)
	return code, nil
}

// PollTraceEngine 询问一次是否已批准：仍在等待时返回 nil，批准后添加或更新服务并设为当前服务。
// 关闭或刷新窗口时页面来不及取消，所以批准后先不保存，等页面再问一次、确认它还在才保存；
// 页面不再询问时，超过 tracePollWait 就放弃。
func (w *Workbench) PollTraceEngine(ctx context.Context, id string) (*schema.AIProvider, error) {
	w.ai.mu.Lock()
	session := w.ai.trace
	w.ai.mu.Unlock()
	if session == nil || session.id != id {
		return nil, context.Canceled
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	if session.idle != nil {
		session.idle.Stop()
	}
	stop := context.AfterFunc(ctx, session.cancel)
	defer stop()
	baseURL, key := session.baseURL, session.key
	var e error
	if key == "" {
		if session.baseURL, session.key, e = session.poll(); e == nil {
			w.awaitPoll(session)
			return nil, nil
		}
	}
	// 只有仍然有效的连接可以保存；取消与保存同时发生时以先到的为准。
	if current := w.endTrace(session); e == nil && !current {
		e = context.Canceled
	}
	if e != nil {
		// 取消不是错误，不记日志。
		if !errors.Is(e, context.Canceled) {
			diag.Log(w.Store.Root, "ai.connect_failed", "preset", tracePreset, "error", diag.Error(e))
		}
		return nil, e
	}
	p, e := w.saveTraceEngine(baseURL, key)
	if e != nil {
		diag.Log(w.Store.Root, "ai.connect_failed", "preset", tracePreset, "error", diag.Error(e))
		return nil, e
	}
	diag.Log(w.Store.Root, "ai.connect_finished", "preset", tracePreset, "provider_id", p.ID)
	return &p, nil
}

// awaitPoll 在界面不再询问时放弃这次连接。
func (w *Workbench) awaitPoll(session *traceSession) {
	session.idle = time.AfterFunc(tracePollWait, func() { w.endTrace(session) })
}

// CancelTraceEngine 结束编号为 id 的连接，之后即使批准也不会保存；id 为空时结束任何进行中的连接（窗口关闭、服务退出）。
func (w *Workbench) CancelTraceEngine(id string) {
	w.ai.mu.Lock()
	session := w.ai.trace
	w.ai.mu.Unlock()
	if session != nil && (id == "" || session.id == id) {
		w.endTrace(session)
	}
}

// endTrace 结束 session，并返回它在此之前是否仍然有效。
func (w *Workbench) endTrace(session *traceSession) bool {
	w.ai.mu.Lock()
	defer w.ai.mu.Unlock()
	current := w.ai.trace == session && session.ctx.Err() == nil
	if w.ai.trace == session {
		w.ai.trace = nil
	}
	session.cancel()
	return current
}

func (w *Workbench) saveTraceEngine(baseURL, key string) (schema.AIProvider, error) {
	input := AIProviderInput{Preset: tracePreset, BaseURL: baseURL, Model: traceModel, Key: &key}
	s := w.Store.Read()
	if i := slices.IndexFunc(s.AIProviders, func(p schema.AIProvider) bool { return p.Preset == tracePreset }); i >= 0 {
		old := s.AIProviders[i]
		input.ID, input.Name = old.ID, old.Name
		if old.Model != "" {
			input.Model = old.Model
		}
	}
	p, e := w.SaveAIProvider(input)
	if e == nil {
		e = w.UseAIProvider(p.ID, "")
	}
	return p, e
}

func (s *traceSession) begin() (string, error) {
	port, e := s.findPort()
	if e != nil {
		return "", e
	}
	var out struct {
		DeviceCode string `json:"device_code"`
		UserCode   string `json:"user_code"`
		ExpiresIn  int    `json:"expires_in"`
		Interval   int    `json:"interval"`
	}
	s.port = port
	status, e := s.post("/oauth/device_authorization", map[string]string{"client_name": traceAppName}, &out)
	if e != nil {
		return "", e
	}
	if status != http.StatusOK || out.DeviceCode == "" || out.UserCode == "" || len(out.UserCode) > 64 || out.ExpiresIn <= 0 {
		return "", msg.Err(msg.ErrTraceFailed, nil)
	}
	s.device = out.DeviceCode
	s.interval = time.Duration(max(out.Interval, 1)) * time.Second
	s.deadline = time.Now().Add(time.Duration(out.ExpiresIn) * time.Second)
	return out.UserCode, nil
}

// poll 询问一次；密钥为空表示仍在等待。
func (s *traceSession) poll() (baseURL, key string, err error) {
	if e := s.sleep(time.Until(s.next)); e != nil {
		return "", "", e
	}
	if time.Now().After(s.deadline) {
		return "", "", msg.Err(msg.ErrTraceExpired, nil)
	}
	var out struct {
		AccessToken string `json:"access_token"`
		BaseURL     string `json:"base_url"`
		Error       string `json:"error"`
	}
	status, e := s.post("/oauth/token", map[string]string{"grant_type": traceGrant, "device_code": s.device}, &out)
	if e != nil {
		return "", "", e
	}
	if status == http.StatusOK {
		if !validTraceKey(out.AccessToken) || !loopbackURL(out.BaseURL) {
			return "", "", msg.Err(msg.ErrTraceFailed, nil)
		}
		return out.BaseURL, out.AccessToken, nil
	}
	switch out.Error {
	case "authorization_pending":
	case "slow_down":
		s.interval += time.Second
	case "access_denied":
		return "", "", msg.Err(msg.ErrTraceDenied, nil)
	case "expired_token":
		return "", "", msg.Err(msg.ErrTraceExpired, nil)
	default:
		return "", "", msg.Err(msg.ErrTraceFailed, nil)
	}
	s.next = time.Now().Add(s.interval)
	return "", "", nil
}

func (s *traceSession) findPort() (int, error) {
	if port := traceEnginePort(); port > 0 {
		return port, nil
	}
	if e := s.ctx.Err(); e != nil {
		return 0, e
	}
	if openTraceEngine() == nil {
		for deadline := time.Now().Add(traceStartWait); time.Now().Before(deadline); {
			if e := s.sleep(500 * time.Millisecond); e != nil {
				return 0, e
			}
			if port := traceEnginePort(); port > 0 {
				return port, nil
			}
		}
	}
	return 0, msg.Err(msg.ErrTraceNotRunning, nil)
}

func (s *traceSession) post(path string, in, out any) (int, error) {
	body, _ := json.Marshal(in)
	req, e := http.NewRequestWithContext(s.ctx, http.MethodPost, "http://127.0.0.1:"+strconv.Itoa(s.port)+path, bytes.NewReader(body))
	if e != nil {
		return 0, e
	}
	req.Header.Set("Content-Type", "application/json")
	res, e := traceClient.Do(req)
	if e != nil {
		if s.ctx.Err() != nil {
			return 0, s.ctx.Err()
		}
		return 0, msg.Err(msg.ErrTraceNotRunning, nil)
	}
	defer res.Body.Close()
	// 重定向等非 JSON 回复按状态码处理。
	_ = json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(out)
	return res.StatusCode, s.ctx.Err()
}

func (s *traceSession) sleep(d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-s.ctx.Done():
		return s.ctx.Err()
	case <-timer.C:
		return s.ctx.Err()
	}
}

// traceEnginePort 读取 Trace Engine 运行时写下的端口，没有运行时返回 0。
func traceEnginePort() int {
	dir, e := os.UserConfigDir()
	if e != nil {
		return 0
	}
	raw, e := os.ReadFile(filepath.Join(dir, "TraceEngine", "gateway.json"))
	if e != nil {
		return 0
	}
	var out struct {
		Port int `json:"port"`
	}
	if json.Unmarshal(raw, &out) != nil || out.Port < 1 || out.Port > 65535 {
		return 0
	}
	return out.Port
}

// loopbackURL 只接受本机地址，密钥和内容不会发往别处。
func loopbackURL(raw string) bool {
	u, e := url.Parse(raw)
	return e == nil && u.Scheme == "http" && u.Hostname() == "127.0.0.1" && u.User == nil
}

func validTraceKey(key string) bool {
	return key != "" && len(key) <= 512 && !strings.ContainsFunc(key, func(r rune) bool { return r <= ' ' || r > '~' })
}
