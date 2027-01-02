// Package engine 管理 audio.cpp 推理进程，并把作品参数转换为引擎请求。
package engine

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"yovoice/internal/audio"
	"yovoice/internal/catalog"
	"yovoice/internal/diag"
	"yovoice/internal/msg"
	"yovoice/internal/platform"
	"yovoice/internal/schema"
)

// Engine 可被并发调用：同一时间只运行一个推理请求，停止会等待当前请求结束。
type Engine struct {
	mu      sync.Mutex
	root    string
	process *exec.Cmd
	done    chan error
	// stopping 标记当前进程是被主动结束的，退出日志据此区分正常停止与意外退出。
	stopping *atomic.Bool
	// settings 是偏好里的引擎运行参数，下次启动引擎时生效；变化后引擎按新参数重启。
	settings      atomic.Pointer[schema.EngineSettings]
	live          atomic.Pointer[liveRuntime]
	endpoint, key string
	client        *http.Client
	// gpu 是内核上次报告的显存，onGPU 在显存变化时通知界面。
	gpuMu sync.Mutex
	gpu   *schema.GPUMemory
	onGPU func(schema.GPUMemory)
}

func New(root string) *Engine {
	ReapOrphan(root)
	return &Engine{root: root, client: &http.Client{Transport: &http.Transport{Proxy: nil}}}
}

// KokoroDir 是 Kokoro 发音库的安装目录；发音库不随安装包分发，下载 Kokoro 模型时写入。
// Configure 更新引擎运行参数（来自偏好），正在运行的引擎在下一次任务时按新参数重启。
func (e *Engine) Configure(settings *schema.EngineSettings) { e.settings.Store(settings) }

func KokoroDir(root string) string { return filepath.Join(root, "runtime", "kokoro") }

// KokoroLibraries 返回当前系统 eSpeak NG 与 MeCab 动态库的文件名。
func KokoroLibraries() [2]string {
	switch runtime.GOOS {
	case "darwin":
		return [2]string{"libespeak-ng.dylib", "libmecab.2.dylib"}
	case "windows":
		return [2]string{"espeak-ng.dll", "libmecab.dll"}
	}
	return [2]string{"libespeak-ng.so", "libmecab.so.2"}
}

// KokoroReady 判断发音库的两个动态库与 eSpeak 数据是否齐全。
func KokoroReady(root string) bool {
	dir, names := KokoroDir(root), KokoroLibraries()
	for _, name := range []string{names[0], names[1], filepath.Join("espeak-ng-data", "phontab")} {
		if info, err := os.Stat(filepath.Join(dir, name)); err != nil || !info.Mode().IsRegular() {
			return false
		}
	}
	return true
}

func pidPath(root string) string { return filepath.Join(root, "runtime", "engine.pid") }

// ReapOrphan 结束上次服务异常退出后残留的推理进程：它仍占用显存和端口，Windows 上还会锁住内核文件。
// 只结束命令行包含本数据目录 server.json 的进程，避免误杀 PID 被复用的其他程序；
// 数据目录由 service.lock 独占，此时不可能有其他服务正在使用这个推理进程。
func ReapOrphan(root string) {
	path := pidPath(root)
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	defer os.Remove(path)
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil || pid <= 1 || pid == os.Getpid() {
		return
	}
	command, err := platform.ProcessCommand(pid)
	if err != nil || !strings.Contains(command, filepath.Join(root, "runtime", "server.json")) {
		return
	}
	platform.KillGroup(pid)
	diag.Log(root, "engine.orphan_killed", "pid", pid)
}
func (e *Engine) Stop() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.stop()
}

// stop 要求调用方持有 mu。
func (e *Engine) stop() {
	if e.process != nil {
		e.stopping.Store(true)
		select {
		case <-e.done:
			// 进程已自行退出：PID 可能已被别的程序复用，不能再按它结束。
		default:
			platform.KillProcess(e.process)
			<-e.done
		}
		e.process = nil
		e.key = ""
		_ = os.Remove(pidPath(e.root))
	}
}

// declaresSession 判断内核随附的模型说明里有没有声明某个会话参数。
func declaresSession(executable, family, name string) bool {
	b, err := os.ReadFile(filepath.Join(filepath.Dir(executable), "model_specs", family+".json"))
	if err != nil {
		return false
	}
	var spec struct {
		Options struct {
			Session []struct {
				Name string `json:"name"`
			} `json:"session"`
		} `json:"options"`
	}
	if json.Unmarshal(b, &spec) != nil {
		return false
	}
	return slices.ContainsFunc(spec.Options.Session, func(o struct {
		Name string `json:"name"`
	}) bool {
		return o.Name == name
	})
}

func (e *Engine) start(ctx context.Context, executable, model string, definition catalog.ModelPackage, backend string, performanceFirst bool, encoderSamples int, progress func(msg.Code, msg.Params), configurations ...*schema.RuntimeSettings) error {
	family, task := definition.Family, definition.Task
	if performanceFirst && (backend == "cuda" || backend == "cuda13") {
		switch family {
		case "ace_step", "qwen3_tts", "yue2", "voxcpm2", "fish_drama3", "minimax_music3":
			sessionOptions := make(map[string]string, len(definition.SessionOptions)+1)
			for key, value := range definition.SessionOptions {
				sessionOptions[key] = value
			}
			sessionOptions[family+".perf_mode"] = "cuda_perf"
			definition.SessionOptions = sessionOptions
		}
	}
	// S2 Pro 默认整段一次解码，显存随长度增长（约 5 MiB/帧），12 GB 显卡念长段会失败；分窗后约 0.5 GB，声音不变。
	// v0.9.8 起才有这个参数，旧内核没声明就不传；用户在设置里改过的值在下面覆盖。
	if family == "fish_audio" && declaresSession(executable, family, "codec_window_frames") {
		definition.SessionOptions = map[string]string{"fish_audio.codec_window_frames": "32"}
	}
	if task == "" {
		task = "tts"
	}
	mode := "offline"
	if len(configurations) > 0 && configurations[0] != nil && configurations[0].Streaming {
		mode = "streaming"
	}
	settings := e.settings.Load()
	if settings != nil {
		sessionOptions := make(map[string]string, len(definition.SessionOptions)+len(settings.Session))
		for key, value := range definition.SessionOptions {
			sessionOptions[key] = value
		}
		for key, value := range settings.Session {
			if strings.HasPrefix(key, family+".") {
				sessionOptions[key] = fmt.Sprint(value)
			}
		}
		definition.SessionOptions = sessionOptions
	}
	configurationJSON, _ := json.Marshal(struct {
		Mode     string                 `json:"mode"`
		Settings *schema.EngineSettings `json:"settings"`
	}{mode, settings})

	key := fmt.Sprintf("%s|%s|%s|%s|%s|%v|%v|%d|%s", executable, model, family, task, backend, definition.LoadOptions, definition.SessionOptions, encoderSamples, configurationJSON)
	if e.process != nil && e.key == key {
		select {
		case <-e.done:
			e.process = nil
		default:
			return nil
		}
	}
	e.stop()
	if _, err := os.Stat(executable); err != nil {
		return msg.Err(msg.ErrRuntimeMissing, nil)
	}
	if _, err := os.Stat(model); err != nil {
		return msg.Err(msg.ErrModelMoved, nil)
	}
	progress(msg.ActivityEngineStart, nil)
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	entry := map[string]any{"id": "index", "family": family, "path": model, "task": task, "mode": mode}
	if len(definition.LoadOptions) > 0 {
		entry["load_options"] = definition.LoadOptions
	}
	session := map[string]any{}
	for k, v := range definition.SessionOptions {
		session[k] = v
	}
	if encoderSamples > 0 {
		if _, explicit := session["voxcpm2.audiovae_encoder_sample_capacity"]; !explicit {
			session["voxcpm2.audiovae_encoder_sample_capacity"] = encoderSamples
		}
	}
	if len(session) > 0 {
		entry["session_options"] = session
	}
	idleSeconds := 300
	if settings != nil && settings.IdleUnloadSeconds != nil {
		idleSeconds = *settings.IdleUnloadSeconds
	}
	config := map[string]any{"host": "127.0.0.1", "port": port, "backend": catalog.ServerBackend(backend), "device": 0, "threads": max(1, min(runtime.NumCPU()/2, 8)), "lazy_load": true, "max_loaded_models": 1, "idle_unload_ms": idleSeconds * 1000, "log_request_body": false, "max_request_body_bytes": 1048576, "models": []any{entry}}
	if settings != nil {
		if settings.Threads > 0 {
			config["threads"] = settings.Threads
		}
		config["device"] = settings.Device
	}
	b, err := json.Marshal(config)
	if err != nil {
		return err
	}
	path := filepath.Join(e.root, "runtime", "server.json")
	if err = platform.WriteFileAtomic(path, b, 0600); err != nil {
		return err
	}
	c := exec.Command(executable, "--config", path, "--no-ui")
	c.Dir = filepath.Dir(executable)
	if family == "kokoro_tts" {
		if !KokoroReady(e.root) {
			return msg.Err(msg.ErrRuntimeMissing, nil)
		}
		dir, names := KokoroDir(e.root), KokoroLibraries()
		c.Env = append(os.Environ(),
			"AUDIOCPP_ESPEAK_LIBRARY="+filepath.Join(dir, names[0]),
			"AUDIOCPP_MECAB_LIBRARY="+filepath.Join(dir, names[1]),
			// 官方小包不包含 eSpeak 数据，统一使用发音库自带的数据目录。
			"AUDIOCPP_ESPEAK_DATA="+filepath.Join(dir, "espeak-ng-data"))
	}
	platform.ConfigureProcess(c)
	// 推理日志追加写入，崩溃后重试重新启动引擎时，上一轮的出错原因仍保留在同一文件中。
	out, err := diag.OpenProcessLog(filepath.Join(e.root, "logs", "engine.log.out"), "engine "+family)
	if err != nil {
		return err
	}
	defer out.Close()
	stderr, err := diag.OpenProcessLog(filepath.Join(e.root, "logs", "engine.log"), "engine "+family)
	if err != nil {
		return err
	}
	device := 0
	if settings != nil {
		device = settings.Device
	}
	c.Stdout = out
	// CUDA 推理时错误输出经管道转写，日志文件要等进程退出、输出写完后才能关闭。
	c.Stderr = e.watchGPU(stderr, backend, device, definition.Size)
	if err = c.Start(); err != nil {
		stderr.Close()
		return err
	}
	// 服务崩溃或被强制结束时不能留下推理进程：Windows 绑定作业对象，其他系统记录 PID 供下次启动清理。
	if err := platform.TieToParent(c); err != nil {
		diag.Log(e.root, "engine.tie_failed", "error", diag.Error(err))
	}
	if err := os.WriteFile(pidPath(e.root), []byte(strconv.Itoa(c.Process.Pid)), 0600); err != nil {
		// 没有 PID 文件，服务崩溃后下次启动无法回收这个推理进程，至少留下记录。
		diag.Log(e.root, "engine.pid_write_failed", "error", diag.Error(err))
	}
	e.process = c
	e.done = make(chan error, 1)
	e.stopping = new(atomic.Bool)
	e.endpoint = fmt.Sprintf("http://127.0.0.1:%d/", port)
	live := &liveRuntime{
		endpoint: e.endpoint,
		status:   Status{ModelID: definition.ID, ModelName: definition.Name, IdleUnloadSeconds: idleSeconds},
		stopping: e.stopping,
	}
	e.live.Store(live)
	done, stopping, pid, launched := e.done, e.stopping, c.Process.Pid, time.Now()
	diag.Log(e.root, "engine.started", "family", family, "task", task, "backend", backend, "pid", pid)
	diag.Go(e.root, "engine.wait", func() {
		err := c.Wait()
		stderr.Close()
		e.live.CompareAndSwap(live, nil)
		event := "engine.exited"
		if stopping.Load() {
			event = "engine.stopped"
		}
		exit := ""
		if err != nil {
			exit = err.Error()
		}
		// 意外退出时 engine.log 里有推理进程自己的错误输出。
		diag.Log(e.root, event, "family", family, "pid", pid, "uptime_s", int(time.Since(launched).Seconds()), "exit", exit)
		done <- err
		close(done)
	})
	attempts := 120
	if family == "kokoro_tts" {
		// 多语言包包含日文词典；首次读取内嵌资源需要更长时间。
		attempts = 1200
	}
	for i := 0; i < attempts; i++ {
		if err = ctx.Err(); err != nil {
			return err
		}
		select {
		case <-e.done:
			e.process = nil
			diag.Log(e.root, "engine.start_failed", "family", family, "pid", pid)
			return msg.Err(msg.ErrEngineStartFailed, nil)
		default:
		}
		probe, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
		req, _ := http.NewRequestWithContext(probe, "GET", e.endpoint+"health", nil)
		res, err := e.client.Do(req)
		healthy := err == nil && res.StatusCode == 200
		if res != nil {
			res.Body.Close()
		}
		cancel()
		if healthy {
			live.ready.Store(true)
			e.key = key
			diag.Log(e.root, "engine.ready", "family", family, "pid", pid, "startup_ms", time.Since(launched).Milliseconds())
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
	diag.Log(e.root, "engine.start_timeout", "family", family, "pid", pid, "attempts", attempts)
	return msg.Err(msg.ErrEngineStartTimeout, nil)
}

// Generate 生成音频写入 output；YuE2 自己规划旋律时一并返回这次所用的旋律谱，其余模型返回空串。
func (e *Engine) Generate(ctx context.Context, executable string, m schema.InstalledModel, backend string, performanceFirst bool, d schema.Draft, voice, emotion, output string, progress func(msg.Code, msg.Params), streamAudio ...func(string) error) (score string, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	defer func() {
		if err != nil {
			e.stop()
		}
		_ = os.Remove(output + ".part")
	}()
	payload, err := BuildRequest(d, voice, emotion)
	if err != nil {
		return "", err
	}
	definition, err := catalog.Lookup(m.ID)
	if err != nil {
		return "", err
	}
	if definition, err = withAdapters(e.root, d, definition); err != nil {
		return "", err
	}
	encoderSamples := 0
	if definition.Family == "xtts_v2" {
		duration, audioErr := audio.Duration(voice)
		if audioErr != nil {
			return "", audioErr
		}
		if duration < 6 || duration > 30 {
			return "", msg.Err(msg.ErrXTTSReferenceDuration, nil)
		}
	}
	if definition.Family == "voxcpm2" {
		encoderSamples = 240000
		if d.RequiresVoice() {
			duration, audioErr := audio.Duration(voice)
			if audioErr != nil {
				return "", audioErr
			}
			if duration < 1 || duration > 60 {
				return "", msg.Err(msg.ErrAudioDuration, nil)
			}
			// VoxCPM2 先重采样到 16 kHz，再按 4 × 640 个采样点补齐；长参考音频按需扩容。
			encoderSamples = max(encoderSamples, int(math.Ceil(duration*16000/2560))*2560)
		}
	}
	if err = e.start(ctx, executable, m.Path, definition, backend, performanceFirst, encoderSamples, progress, d.Runtime); err != nil {
		return "", err
	}
	played := ""
	// 用了作曲 LoRA 又没给谱时，先在同一个会话里只出谱：强度过大时模型会写出缺调号、拍号的乱谱，
	// 在这里停下，不再花几分钟把乱谱唱出来。谱面正常就按这份谱演唱，和一次跑完等价（复现时也是把自己写的谱补进请求）；
	// 只是正文有小问题时照原样一次跑完，不因为这道检查拦下本来能唱的歌。
	if definition.Family == "yue2" && !d.Instrumental && strings.TrimSpace(d.Abc) == "" && composing(d) {
		options, _ := payload["request"].(map[string]any)["options"].(map[string]any)
		options["stop_after"] = "abc"
		progress(msg.ActivityPlanMelody, nil)
		planned, err := e.run(ctx, payload)
		if err != nil {
			return "", err
		}
		delete(options, "stop_after")
		if abc, _, _ := planned.score(); abc != "" {
			switch planCheck(abc) {
			case planUsable:
				d.Abc, played = abc, abc
				if payload, err = BuildRequest(d, voice, emotion); err != nil {
					return "", err
				}
			case planGarbled:
				return "", msg.Err(msg.ErrMelodyGarbled, nil)
			}
		}
	}
	// YuE2 纯音乐：没谱时先在同一个会话里出谱，再把人声旋律移到器乐声部后生成；
	// 返回实际演奏的谱，存进这一版，之后可以载入编辑。
	if definition.Family == "yue2" && d.Instrumental {
		if strings.TrimSpace(d.Abc) == "" {
			plan, _ := payload["request"].(map[string]any)["options"].(map[string]any)
			plan["stop_after"] = "abc"
			progress(msg.ActivityPlanMelody, nil)
			planned, err := e.run(ctx, payload)
			if err != nil {
				return "", err
			}
			if d.Abc, _, _ = planned.score(); d.Abc == "" {
				return "", msg.Err(msg.ErrMelodyEmpty, nil)
			}
		}
		if played, err = instrumentalScore(d.Abc); err != nil {
			return "", err
		}
		if payload, err = BuildRequest(d, voice, emotion); err != nil {
			return "", err
		}
	}
	// YuE2 一并导出语义 token，存成旁注，之后可以只换音色精确复现（见 replay.go）。
	if definition.Family == "yue2" {
		payload["request"].(map[string]any)["options"].(map[string]any)["export_semantic"] = true
	}
	progress(msg.ActivitySynthesizing, nil)
	var result taskResult
	if d.Runtime != nil && d.Runtime.Streaming {
		var callback func(string) error
		if len(streamAudio) > 0 {
			callback = streamAudio[0]
		}
		result, err = e.runStream(ctx, payload, callback)
	} else {
		result, err = e.run(ctx, payload)
	}
	if err != nil {
		return "", err
	}
	if result.Audio == "" {
		return "", msg.Err(msg.ErrEngineNoAudio, nil)
	}
	progress(msg.ActivitySavingAudio, nil)
	wav, err := base64.StdEncoding.DecodeString(result.Audio)
	if err != nil {
		return "", err
	}
	if err = os.WriteFile(output+".part", wav, 0600); err != nil {
		return "", err
	}
	if _, err = audio.Duration(output + ".part"); err != nil {
		return "", err
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	if score, _, _ = result.score(); played != "" {
		score = played
	}
	if err = os.Rename(output+".part", output); err != nil {
		return "", err
	}
	if definition.Family == "yue2" {
		writeSemantic(output, payload, result.semanticCodes(), score)
	}
	return score, nil
}

// PlanMelody 只运行 YuE2 的规划阶段（stop_after=abc），返回带和弦的旋律谱和是否因长度上限被截断。
func (e *Engine) PlanMelody(ctx context.Context, executable string, m schema.InstalledModel, backend string, performanceFirst bool, d schema.Draft, progress func(msg.Code, msg.Params)) (score string, truncated bool, err error) {
	return e.writeMelody(ctx, executable, m, backend, performanceFirst, d, func(map[string]any) {}, func() { progress(msg.ActivityPlanMelody, nil) }, progress)
}

// MelodyPassage 是接着已有的谱往下写的请求：Prompt 是选区之前的谱，停在人声行该写音符的位置；
// Chords 表示谱里有和弦；Bars 是要写的小节数，用来定写作上限。
// Steady 在前几次没写出能接上的小节后设为真：按作品原来的采样写得更稳，写作上限也放宽一倍。
type MelodyPassage struct {
	Prompt string
	Chords bool
	Bars   int
	Seed   int
	Steady bool
}

// 接着写时的随机性。按出谱的默认值（温度 0.7）接着写，开头几小节几乎总和原来一样；调到 1 才会写出不同的旋律，
// 调、和弦与字数仍然跟着前文。作品里设得更高时用作品的。
const (
	passageTemperature = 1.0
	passageTopP        = 0.95
)

// ContinueMelody 让 YuE2 接着 p.Prompt 往下写谱，返回新写的部分（不含 Prompt），由调用方截取需要的小节。
// 内核的出谱阶段没有续写参数，但分词时会识别正文里的 <abc> 标记：把开了头的谱接在歌词后面，模型就从断处往下写。
func (e *Engine) ContinueMelody(ctx context.Context, executable string, m schema.InstalledModel, backend string, performanceFirst bool, d schema.Draft, p MelodyPassage, report func(), progress func(msg.Code, msg.Params)) (string, error) {
	written, _, err := e.writeMelody(ctx, executable, m, backend, performanceFirst, d, func(request map[string]any) {
		options := request["options"].(map[string]any)
		lyrics := fmt.Sprintf("%v\n<abc>%s", options["lyrics"], p.Prompt)
		request["text"], options["lyrics"], options["seed"] = lyrics, lyrics, p.Seed
		options["cot"] = "melody"
		if p.Chords {
			options["cot"] = "full"
		}
		// 人声和伴奏两行一小节平均约 30 个 token，写够就停，不让它把后面整首都写完。模型习惯四小节一组，
		// 只要一两小节也按一组给，不然人声写完就停了，轮不到伴奏那一行。
		limit := 40 * (max(p.Bars, 4) + 1)
		if p.Steady {
			limit *= 2
		} else {
			temperature, _ := options["abc_temperature"].(float64)
			topP, _ := options["abc_top_p"].(float64)
			options["abc_temperature"], options["abc_top_p"] = max(temperature, passageTemperature), max(topP, passageTopP)
		}
		options["abc_max_tokens"] = limit
	}, report, progress)
	return written, err
}

// writeMelody 运行 YuE2 的规划阶段；adjust 在发送前改写请求，report 在引擎就绪、开始写谱时调用。
func (e *Engine) writeMelody(ctx context.Context, executable string, m schema.InstalledModel, backend string, performanceFirst bool, d schema.Draft, adjust func(request map[string]any), report func(), progress func(msg.Code, msg.Params)) (score string, truncated bool, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	defer func() {
		if err != nil {
			e.stop()
		}
	}()
	d.Abc = ""
	payload, err := BuildRequest(d, "", "")
	if err != nil {
		return "", false, err
	}
	definition, err := catalog.Lookup(m.ID)
	if err != nil {
		return "", false, err
	}
	if definition.Family != "yue2" {
		return "", false, msg.Err(msg.ErrModelUnsupported, nil)
	}
	if definition, err = withAdapters(e.root, d, definition); err != nil {
		return "", false, err
	}
	request := payload["request"].(map[string]any)
	request["options"].(map[string]any)["stop_after"] = "abc"
	adjust(request)
	if err = e.start(ctx, executable, m.Path, definition, backend, performanceFirst, 0, progress); err != nil {
		return "", false, err
	}
	report()
	result, err := e.run(ctx, payload)
	if err != nil {
		return "", false, err
	}
	score, truncated, ok := result.score()
	if !ok {
		return "", false, msg.Err(msg.ErrMelodyEmpty, nil)
	}
	return score, truncated, nil
}

// Transcribe 用 SheetSage2 把一首歌扒成旋律谱；wav 是已转换好的本地音频路径。
func (e *Engine) Transcribe(ctx context.Context, executable string, m schema.InstalledModel, backend, wav string, progress func(msg.Code, msg.Params)) (score string, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	defer func() {
		if err != nil {
			e.stop()
		}
	}()
	definition, err := catalog.Lookup(m.ID)
	if err != nil {
		return "", err
	}
	if definition.Family != "sheetsage2" {
		return "", msg.Err(msg.ErrModelUnsupported, nil)
	}
	if err = e.start(ctx, executable, m.Path, definition, backend, false, 0, progress); err != nil {
		return "", err
	}
	progress(msg.ActivityTranscribe, nil)
	result, err := e.run(ctx, map[string]any{"model": "index", "request": map[string]any{"audio": wav}})
	if err != nil {
		return "", err
	}
	score, _, ok := result.score()
	if !ok {
		return "", msg.Err(msg.ErrMelodyEmpty, nil)
	}
	return score, nil
}

// StemRate 是 HTDemucs 要求的输入采样率；单声道输入由内核复制成双声道。
const StemRate = 44100

// SeparateStems 用 HTDemucs 6-stem 把 wav（44.1 kHz）分成六轨，按内核给出的顺序写成 dir/<分轨>.wav，返回分轨名
// （drums、bass、other、vocals、guitar、piano）。
func (e *Engine) SeparateStems(ctx context.Context, executable string, m schema.InstalledModel, backend, wav, dir string, progress func(msg.Code, msg.Params)) (stems []string, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	defer func() {
		if err != nil {
			e.stop()
		}
	}()
	definition, err := catalog.Lookup(m.ID)
	if err != nil {
		return nil, err
	}
	if definition.Family != "htdemucs_6stems" {
		return nil, msg.Err(msg.ErrModelUnsupported, nil)
	}
	if err = e.start(ctx, executable, m.Path, definition, backend, false, 0, progress); err != nil {
		return nil, err
	}
	progress(msg.ActivitySeparateStems, nil)
	var order []string
	written, err := e.runStems(ctx, map[string]any{"model": "index", "request": map[string]any{"audio": wav}}, func(id string) string {
		if !validStem(id) {
			return ""
		}
		order = append(order, id)
		return filepath.Join(dir, id+".wav")
	})
	if err != nil {
		return nil, err
	}
	for _, id := range order {
		if written[id] != "" {
			stems = append(stems, id)
		}
	}
	if len(stems) == 0 {
		return nil, msg.Err(msg.ErrEngineNoAudio, nil)
	}
	return stems, nil
}

// validStem 只接受小写字母与下划线组成的分轨名，避免内核返回的名字被当成路径。
func validStem(id string) bool {
	if id == "" || len(id) > 32 {
		return false
	}
	for _, r := range id {
		if (r < 'a' || r > 'z') && r != '_' {
			return false
		}
	}
	return true
}

// TranscribeMIDI 用 MuScriptor 把 wav 转为多乐器 MIDI（含鼓），返回 SMF 文件字节；instruments 非空时只转这些乐器。
func (e *Engine) TranscribeMIDI(ctx context.Context, executable string, m schema.InstalledModel, backend, wav string, instruments []string, progress func(msg.Code, msg.Params)) (midi []byte, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	defer func() {
		if err != nil {
			e.stop()
		}
	}()
	definition, err := catalog.Lookup(m.ID)
	if err != nil {
		return nil, err
	}
	if definition.Family != "muscriptor" {
		return nil, msg.Err(msg.ErrModelUnsupported, nil)
	}
	if err = e.start(ctx, executable, m.Path, definition, backend, false, 0, progress); err != nil {
		return nil, err
	}
	progress(msg.ActivityTranscribeMIDI, nil)
	options := map[string]string{"output_format": "midi"}
	if len(instruments) > 0 {
		options["instruments"] = strings.Join(instruments, ",")
	}
	result, err := e.run(ctx, map[string]any{"model": "index", "request": map[string]any{"audio": wav, "options": options}})
	if err != nil {
		return nil, err
	}
	for _, a := range result.Artifacts {
		if a.Meta["format"] != "midi" {
			continue
		}
		if b, err := base64.StdEncoding.DecodeString(a.Payload); err == nil && bytes.HasPrefix(b, []byte("MThd")) {
			return b, nil
		}
	}
	return nil, msg.Err(msg.ErrMidiEmpty, nil)
}

// AlignedWord 是强制对齐给出的一个字（拉丁文为一个词）及其起止秒数。
type AlignedWord struct {
	Word  string  `json:"word"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

// alignerRate 是 Qwen3 Forced Aligner 的输入采样率，返回的时间也以这个采样率的样本数计。
const alignerRate = 16000

// packageStage 在多文件工具包（歌词对齐包、语音识别包）里找出某一步的模型文件，并给出启动内核所需的家族与任务。
// 这些包都带 Qwen3 Forced Aligner，装了哪个都能做逐字对齐。
func packageStage(m schema.InstalledModel, prefix, family, task string) (string, catalog.ModelPackage, error) {
	definition, err := catalog.Lookup(m.ID)
	if err != nil {
		return "", definition, err
	}
	if definition.Family != "lyric_align" && definition.Family != "qwen3_asr" && definition.Family != "confucius4_r2t2" && definition.Family != "moss_transcribe_diarize" {
		return "", definition, msg.Err(msg.ErrModelUnsupported, nil)
	}
	for _, f := range definition.Files {
		if strings.HasPrefix(f.Path, prefix) {
			return filepath.Join(m.Path, filepath.FromSlash(f.Path)), catalog.ModelPackage{ID: definition.ID, Family: family, Task: task}, nil
		}
	}
	return "", definition, msg.Err(msg.ErrModelUnsupported, nil)
}

// SeparateVocals 用 BS-RoFormer 从混音快速分出人声（单遍推理），写到 output；input 须为 44.1 kHz WAV。
// 歌词对齐只需要听得清人声，单遍推理比包内默认的 4 次重叠快约 4 倍。
func (e *Engine) SeparateVocals(ctx context.Context, executable string, m schema.InstalledModel, backend, input, output string, progress func(msg.Code, msg.Params)) error {
	return e.SplitVocals(ctx, executable, m, backend, input, output, "", true, progress)
}

// SplitVocals 用 BS-RoFormer 把混音分成人声（vocals）和伴奏（instrumental，混音减人声），instrumental 为空时只写人声。
// 模型可以是单独下载的 BS-RoFormer，也可以是歌词对齐或语音识别包里带的那一份。fast 为假时用包内默认的
// 4 次重叠推理，音质最好，用于分轨。
func (e *Engine) SplitVocals(ctx context.Context, executable string, m schema.InstalledModel, backend, input, vocals, instrumental string, fast bool, progress func(msg.Code, msg.Params)) (err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	defer func() {
		if err != nil {
			e.stop()
		}
	}()
	path, definition := m.Path, catalog.ModelPackage{}
	if definition, err = catalog.Lookup(m.ID); err != nil {
		return err
	}
	if definition.Family != "bs_roformer" {
		if path, definition, err = packageStage(m, "BS-RoFormer", "bs_roformer", "sep"); err != nil {
			return err
		}
	}
	if fast {
		definition.SessionOptions = map[string]string{"bs_roformer.num_overlap": "1"}
	}
	if err = e.start(ctx, executable, path, definition, backend, false, 0, progress); err != nil {
		return err
	}
	progress(msg.ActivitySeparateVocals, nil)
	outputs := map[string]string{"vocals": vocals, "instrumental": instrumental}
	written, err := e.runStems(ctx, map[string]any{"model": "index", "request": map[string]any{"audio": input}}, func(id string) string { return outputs[id] })
	if err != nil {
		return err
	}
	if written["vocals"] == "" || (instrumental != "" && written["instrumental"] == "") {
		return msg.Err(msg.ErrEngineNoAudio, nil)
	}
	return nil
}

// AlignWords 用歌词对齐包或语音识别包里的 Qwen3 Forced Aligner 把 text 逐字对到 wav（16 kHz 人声）上；
// language 是 Chinese、English 这类英文语言名。返回的时间相对于 wav 开头。
func (e *Engine) AlignWords(ctx context.Context, executable string, m schema.InstalledModel, backend, wav, text, language string, progress func(msg.Code, msg.Params)) (words []AlignedWord, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	defer func() {
		if err != nil {
			e.stop()
		}
	}()
	path, definition, err := packageStage(m, "Qwen3-ForcedAligner", "qwen3_forced_aligner", "align")
	if err != nil {
		return nil, err
	}
	if err = e.start(ctx, executable, path, definition, backend, false, 0, progress); err != nil {
		return nil, err
	}
	result, err := e.run(ctx, map[string]any{"model": "index", "request": map[string]any{"audio": wav, "text": text, "language": language,
		"options": map[string]string{"clamp_timestamps_to_audio": "true"}}})
	if err != nil {
		return nil, err
	}
	for _, w := range result.Words {
		words = append(words, AlignedWord{Word: w.Word, Start: float64(w.StartSample) / alignerRate, End: float64(w.EndSample) / alignerRate})
	}
	return words, nil
}

// Recognition 是一次语音识别的结果：文字带标点，Words 是逐词时间（只在要求时间时返回，不含标点）。
// Turns 只有区分说话人的模型（见 catalog.Diarizes）才有：按时间顺序的分句，Text 是各句按行相连。
type Recognition struct {
	Text     string
	Language string
	Words    []AlignedWord
	Turns    []SpeakerTurn
}

// SpeakerTurn 是一位说话人连续说的一句，时间以秒计，相对于送去识别的音频开头。
type SpeakerTurn struct {
	Speaker string
	Text    string
	Start   float64
	End     float64
}

// diarizeTokens 是 MOSS-Transcribe-Diarize 一次最多生成的字数（token）。模型默认 5120，只够几分钟的多人对话；
// 按每秒 10 个（文字加时间与说话人标记，留足余量）估算，至少保持默认值。上下文共 131072，
// 音频按每秒约 12.5 个占用，60 分钟一段时两者相加仍在上限以内（转写按 catalog.Diarizes 切成至多 60 分钟一段）。
func diarizeTokens(seconds float64) int {
	return max(5120, int(seconds*10)+512)
}

// Recognize 用语音识别模型把一段 16 kHz 单声道语音转成文字。timestamps 为真时给出逐词时间，整段一次识别不再切块，
// 调用方要把音频切到 30 秒左右以内：Qwen3 ASR 由包内的 Qwen3 Forced Aligner 对齐（会话始终配置对齐模型，识别参考文本
// 和转写共用同一个已启动的引擎）；Parakeet TDT 是单文件模型，逐词时间来自解码本身。Confucius4-R2T2 不给时间，
// Words 为空，调用方识别完全部片段后再用包内的对齐模型调 AlignWords（见 catalog.AlignsSeparately）。
func (e *Engine) Recognize(ctx context.Context, executable string, m schema.InstalledModel, backend, wav string, timestamps bool, progress func(msg.Code, msg.Params)) (result Recognition, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	defer func() {
		if err != nil {
			e.stop()
		}
	}()
	path, definition := m.Path, catalog.ModelPackage{}
	if definition, err = catalog.Lookup(m.ID); err != nil {
		return result, err
	}
	switch definition.Family {
	case "confucius4_r2t2":
		if path, definition, err = packageStage(m, definition.RemotePath, "confucius4_r2t2", "asr"); err != nil {
			return result, err
		}
	case "qwen3_asr":
		if path, definition, err = packageStage(m, "Qwen3-ASR", "qwen3_asr", "asr"); err != nil {
			return result, err
		}
	case "moss_transcribe_diarize":
		if path, definition, err = packageStage(m, "MOSS-Transcribe-Diarize", "moss_transcribe_diarize", "asr"); err != nil {
			return result, err
		}
	}
	if definition.Family == "qwen3_asr" {
		aligner, _, err := packageStage(m, "Qwen3-ForcedAligner", "qwen3_forced_aligner", "align")
		if err != nil {
			return result, err
		}
		definition.SessionOptions = map[string]string{"qwen3_asr.forced_aligner_path": aligner}
	}
	if err = e.start(ctx, executable, path, definition, backend, false, 0, progress); err != nil {
		return result, err
	}
	// 引擎就绪后报告“正在识别”；分段转写的调用方把它换成带段数的进度。
	progress(msg.ActivityRecognize, nil)
	request := map[string]any{"audio": wav, "text": ""}
	if catalog.Diarizes(definition.Family) {
		seconds, err := audio.Duration(wav)
		if err != nil {
			return result, err
		}
		request["options"] = map[string]string{"max_tokens": strconv.Itoa(diarizeTokens(seconds))}
	} else if timestamps && !catalog.AlignsSeparately(definition.Family) {
		// 发布包不带引擎默认的 VAD 模型，切段由调用方按停顿完成，这里整段送入。Parakeet 的时间不会超出输入，没有对应的限制项。
		options := map[string]string{"return_timestamps": "true", "audio_chunk_mode": "none"}
		if definition.Family == "qwen3_asr" {
			options["clamp_timestamps_to_audio"] = "true"
		}
		request["options"] = options
	}
	out, err := e.run(ctx, map[string]any{"model": "index", "request": request})
	if err != nil {
		return result, err
	}
	result = Recognition{Text: strings.TrimSpace(out.Text), Language: out.Language}
	if catalog.Diarizes(definition.Family) {
		// 原始文字夹着“[0.00][S01]……[3.20]”这样的时间与说话人标记，文字改由各句拼成，每句一行，字幕在说话人切换处换行。
		lines := make([]string, 0, len(out.Turns))
		for _, t := range out.Turns {
			text := strings.TrimSpace(t.Text)
			if text == "" || t.EndSample < t.StartSample {
				continue
			}
			lines = append(lines, text)
			result.Turns = append(result.Turns, SpeakerTurn{Speaker: t.Speaker, Text: text, Start: float64(t.StartSample) / alignerRate, End: float64(t.EndSample) / alignerRate})
		}
		result.Text = strings.Join(lines, "\n")
	}
	for _, w := range out.Words {
		// Parakeet 把紧跟的标点并进词里；字幕断句要靠词与词之间的标点，这里和对齐模型一样只留词本身。
		word := strings.TrimFunc(w.Word, func(r rune) bool { return unicode.IsPunct(r) || unicode.IsSpace(r) })
		if word == "" {
			continue
		}
		result.Words = append(result.Words, AlignedWord{Word: word, Start: float64(w.StartSample) / alignerRate, End: float64(w.EndSample) / alignerRate})
	}
	return result, nil
}

// taskResult 是 /v1/tasks/run 的结果：音频为 base64 WAV，附加产物（如 ABC 谱）也以 base64 承载；
// 分离任务的各个分轨在 named_audio_outputs，对齐任务的逐字时间在 words（以样本数计），识别任务的文字在 text。
type taskResult struct {
	Text     string `json:"text"`
	Language string `json:"language"`
	Audio    string `json:"audio"`
	Stems    []struct {
		ID    string `json:"id"`
		Audio string `json:"audio"`
	} `json:"named_audio_outputs"`
	Words []struct {
		Word        string `json:"word"`
		StartSample int64  `json:"start_sample"`
		EndSample   int64  `json:"end_sample"`
	} `json:"words"`
	// Turns 是区分说话人的识别模型给出的分句，时间以输入音频的样本数计。
	Turns []struct {
		Speaker     string `json:"speaker_id"`
		Text        string `json:"text"`
		StartSample int64  `json:"start_sample"`
		EndSample   int64  `json:"end_sample"`
	} `json:"speaker_turns"`
	Artifacts []struct {
		ID      string            `json:"id"`
		Payload string            `json:"payload"`
		Meta    map[string]string `json:"meta"`
	} `json:"artifacts"`
}

// score 取出 ABC 格式的产物；YuE2 只在自己规划时附带，按给定谱演唱时没有。
func (r taskResult) score() (string, bool, bool) {
	for _, a := range r.Artifacts {
		if a.Meta["format"] != "abc" {
			continue
		}
		b, err := base64.StdEncoding.DecodeString(a.Payload)
		if err != nil || len(bytes.TrimSpace(b)) == 0 {
			continue
		}
		return string(b), a.Meta["truncated"] == "true", true
	}
	return "", false, false
}

// run 要求调用方持有 mu 且引擎已启动。
func (e *Engine) run(ctx context.Context, payload map[string]any) (taskResult, error) {
	var result taskResult
	b, err := json.Marshal(payload)
	if err != nil {
		return result, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", e.endpoint+"v1/tasks/run", bytes.NewReader(b))
	if err != nil {
		return result, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := e.client.Do(req)
	if err != nil {
		return result, e.crashed(ctx, err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
		_ = os.WriteFile(filepath.Join(e.root, "logs", "last-inference-error.txt"), b, 0600)
		return result, msg.Err(msg.ErrGenerateFailed, nil)
	}
	if err = json.NewDecoder(io.LimitReader(res.Body, 256<<20)).Decode(&result); err != nil {
		return result, e.crashed(ctx, err)
	}
	return result, nil
}

// crashed 判断推理中途断开的连接是不是引擎进程退出造成的：Windows 上表现为“远程主机强迫关闭了一个现有的连接”，
// 容易被误认为网络问题。引擎随即退出时改报“引擎意外退出”，并附上 engine.log 的最后一行（通常是断言或内存分配失败）；
// 等它退出也让退出日志先于调用方的 stop 记下，意外退出不会被记成主动停止。
func (e *Engine) crashed(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return err
	}
	var exit error
	select {
	case exit = <-e.done:
	case <-time.After(2 * time.Second):
		return err
	}
	detail := lastLogError(filepath.Join(e.root, "logs", "engine.log"))
	if detail == "" && exit != nil {
		detail = exit.Error()
	}
	if detail == "" {
		detail = err.Error()
	}
	return msg.Err(msg.ErrEngineCrashed, msg.Params{"detail": detail})
}

// lastLogError 返回本次引擎输出的最后一行错误（断言、内存不足等），只读最后 4 KB；没有时返回空。
func lastLogError(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	if info, err := f.Stat(); err == nil && info.Size() > 4096 {
		_, _ = f.Seek(-4096, io.SeekEnd)
	}
	b, _ := io.ReadAll(f)
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if strings.HasPrefix(line, "=====") {
			return ""
		}
		lower := strings.ToLower(line)
		for _, mark := range []string{"assert", "error", "failed", "abort", "exception", "out of memory"} {
			if strings.Contains(lower, mark) {
				if len(line) > 300 {
					line = line[:300]
				}
				return line
			}
		}
	}
	return ""
}
