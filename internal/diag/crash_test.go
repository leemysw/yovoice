package diag

import (
	"archive/zip"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMarkRunningDetectsUncleanExit(t *testing.T) {
	root := t.TempDir()
	MarkRunning(root)() // 正常退出：标记被删除，下次启动不报崩溃。
	MarkRunning(root)   // 这次没有清除标记，模拟崩溃或被强制结束。
	defer MarkRunning(root)()
	page, err := Query(root, Filter{Text: "service.crashed"})
	if err != nil || page.Total != 1 {
		t.Fatalf("应只记录一次异常退出: total=%d err=%v", page.Total, err)
	}
	if page.Entries[0].Level != "ERROR" || page.Entries[0].Fields["previous_start"] == "" {
		t.Fatalf("异常退出记录不完整: %+v", page.Entries[0])
	}
}

func TestMarkRunningCleanupReleasesCrashLog(t *testing.T) {
	root := t.TempDir()
	cleanup := MarkRunning(root)
	cleanup()
	// 重复调用清理应保持幂等，不出错也不影响后续删除。
	cleanup()
	if err := os.Remove(filepath.Join(root, "logs", CrashLog)); err != nil {
		t.Fatalf("清理后应释放 crash.log 句柄: %v", err)
	}

	first := t.TempDir()
	second := t.TempDir()
	stale := MarkRunning(first)
	active := MarkRunning(second)
	defer active()
	crashOutputMu.Lock()
	activeEpoch := crashOutputEpoch
	crashOutputMu.Unlock()
	stale()
	if _, err := os.Stat(filepath.Join(first, "logs", runningMarker)); !os.IsNotExist(err) {
		t.Fatalf("旧清理函数应删除自身标记文件: err=%v", err)
	}
	crashOutputMu.Lock()
	afterStale := crashOutputEpoch
	crashOutputMu.Unlock()
	if afterStale != activeEpoch {
		t.Fatalf("旧清理函数不应释放新的崩溃输出句柄: epoch=%d want=%d", afterStale, activeEpoch)
	}
	if runtime.GOOS == "windows" {
		if err := os.Remove(filepath.Join(second, "logs", CrashLog)); err == nil {
			t.Fatal("旧清理函数不应释放新的 crash.log 句柄")
		}
	}
	active()
	crashOutputMu.Lock()
	afterActive := crashOutputEpoch
	crashOutputMu.Unlock()
	if afterActive == activeEpoch {
		t.Fatal("新清理函数应释放崩溃输出句柄")
	}
	if err := os.Remove(filepath.Join(second, "logs", CrashLog)); err != nil {
		t.Fatalf("新清理函数应释放 crash.log 句柄: %v", err)
	}
}

func TestSummarizeReportsCrashAndErrorCodesOnly(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "logs"), 0700); err != nil {
		t.Fatal(err)
	}
	Log(root, "engine.stopped", "family", "kokoro_tts")
	Log(root, "generation.failed", "error", map[string]any{"code": "err.generateFailed", "params": map[string]any{"detail": "/Users/me/secret.wav"}})
	Log(root, "engine.exited", "family", "soulx_singer", "exit", "signal: segmentation fault")
	// 没有归类的错误：issue 里写出是哪类操作、哪个模型出的错；像路径的模型字段不写。
	Log(root, "operation.finished", "kind", "generate", "model_id", "qwen3-tts-base", "status", "failed", "error", map[string]any{"code": "err.unknown", "params": map[string]any{"detail": "open /Users/me/a.wav"}})
	Log(root, "operation.finished", "kind", "convert", "model_id", "/Users/me/models", "status", "failed", "error", map[string]any{"code": "err.unknown"})
	report, err := Summarize(root, Environment{Version: "0.10.0", Engine: "v0.9.6", Backend: "metal", Recommended: "v0.9.9"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if report.Crash == nil || report.Crash.Kind != "engine" || report.Crash.Family != "soulx_singer" {
		t.Fatalf("应识别推理引擎意外退出: %+v", report.Crash)
	}
	if len(report.Problems) != 3 || report.Problems[2].Code != "err.generateFailed" {
		t.Fatalf("错误摘要不对: %+v", report.Problems)
	}
	link, err := url.Parse(report.IssueURL)
	if err != nil || link.Host != "github.com" || link.Path != "/leemysw/yovoice/issues/new" {
		t.Fatalf("issue 地址无效: %s", report.IssueURL)
	}
	body := link.Query().Get("body")
	for _, want := range []string{"yovoice: 0.10.0", "audio.cpp v0.9.6 (metal)", "inference engine exited unexpectedly (soulx_singer)", "generation.failed (err.generateFailed)",
		"older than the recommended v0.9.9", "operation.finished generate qwen3-tts-base (err.unknown)", "operation.finished convert (err.unknown)"} {
		if !strings.Contains(body, want) {
			t.Fatalf("issue 正文缺少 %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, "secret.wav") || strings.Contains(body, "/Users/me") {
		t.Fatalf("issue 正文不应包含错误参数里的路径:\n%s", body)
	}
	if !strings.HasPrefix(link.Query().Get("title"), "[Crash]") {
		t.Fatalf("有异常退出时标题应标记 Crash: %s", link.Query().Get("title"))
	}
}

func TestSummarizeSeparatesForcedExitFromCrash(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "logs"), 0700); err != nil {
		t.Fatal(err)
	}
	// 上次运行没有崩溃输出：被强制结束、系统重启或断电，不算程序崩溃。
	Log(root, "service.crashed", "previous_start", "2026-12-03T03:46:20Z", "crash_log", "no")
	report, err := Summarize(root, Environment{Version: "0.10.0"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if report.Crash == nil || report.Crash.Kind != "ended" {
		t.Fatalf("没有崩溃输出时应记为被结束: %+v", report.Crash)
	}
	link, err := url.Parse(report.IssueURL)
	if err != nil {
		t.Fatal(err)
	}
	if title := link.Query().Get("title"); !strings.HasPrefix(title, "[Bug]") {
		t.Fatalf("被强制结束不应标记 Crash: %s", title)
	}
	if body := link.Query().Get("body"); !strings.Contains(body, "Last unclean exit") || strings.Contains(body, "Last crash") {
		t.Fatalf("issue 正文应写明是没有正常退出而非崩溃:\n%s", body)
	}

	Log(root, "service.crashed", "previous_start", "2026-12-04T03:46:20Z", "crash_log", "yes")
	if report, err = Summarize(root, Environment{Version: "0.10.0"}, time.Now()); err != nil || report.Crash == nil || report.Crash.Kind != "service" {
		t.Fatalf("有崩溃输出时应记为崩溃: %+v err=%v", report.Crash, err)
	}
}

func TestBundleKeepsEngineLogTail(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "logs")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	head := strings.Repeat("a", engineLogTail)
	if err := os.WriteFile(filepath.Join(dir, "engine.log"), []byte(head+"GGML_ASSERT failed\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"engine.log.out", runningMarker, CrashLog} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(t.TempDir(), "bundle.zip")
	if err := Bundle(root, path, "0.10.0"); err != nil {
		t.Fatal(err)
	}
	archive, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	files := map[string]int64{}
	for _, f := range archive.File {
		files[f.Name] = int64(f.UncompressedSize64)
	}
	if size, ok := files["logs/engine.log"]; !ok || size != engineLogTail {
		t.Fatalf("engine.log 应只收最后 %d 字节: %v", engineLogTail, files)
	}
	if _, ok := files["logs/"+CrashLog]; !ok {
		t.Fatalf("应收录 crash.log: %v", files)
	}
	for _, name := range []string{"logs/engine.log.out", "logs/" + runningMarker} {
		if _, ok := files[name]; ok {
			t.Fatalf("不应收录 %s", name)
		}
	}
}

func TestCrashReportNames(t *testing.T) {
	for name, want := range map[string]bool{
		"audiocpp_server-2026-11-24-101010":   true,
		"VoiceWorkbenchMac-2026-11-24-101010": true,
		"yovoice-service-2026-11-24-101010":   true,
		"Safari-2026-11-24-101010":            false,
		"audiocpp_serverx-2026":               false,
	} {
		if isCrashOf(name, "-") != want {
			t.Errorf("isCrashOf(%q) = %v", name, !want)
		}
	}
	for name, want := range map[string]bool{
		"yovoice.exe_3f2a_1":       true,
		"yovoice-service.e_8c1d_2": true,
		"audiocpp_server.exe_aa_3": true,
		"yovoicehelper.exe_aa_3":   false,
	} {
		if isCrashOf(name, ".") != want {
			t.Errorf("isCrashOf(%q, \".\") = %v", name, !want)
		}
	}
}
