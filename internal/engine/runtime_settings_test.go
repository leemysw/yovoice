package engine

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
	"yovoice/internal/catalog"
	"yovoice/internal/msg"
	"yovoice/internal/schema"
	"yovoice/internal/store"
)

func TestEngineRuntimeSettingsReachServerAndInvalidateCache(t *testing.T) {
	root := t.TempDir()
	s, err := store.New(root)
	must(t, err)
	defer s.Close()
	e := New(root)
	defer e.Stop()
	path := filepath.Join(root, "model.gguf")
	must(t, os.WriteFile(path, []byte("fixture"), 0600))
	bin, err := os.Executable()
	must(t, err)
	definition, err := catalog.Lookup("index-2.5-q8")
	must(t, err)
	idle := 45
	settings := &schema.EngineSettings{Threads: 3, Device: 2, IdleUnloadSeconds: &idle, Session: map[string]any{"index_tts2.speaker_cache_slots": float64(0), "index_tts2.mem_saver": true, "kokoro_tts.weight_context_mb": float64(128)}}
	streaming := &schema.RuntimeSettings{Streaming: true}
	e.Configure(settings)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	progress := func(msg.Code, msg.Params) {}
	must(t, e.start(ctx, bin, path, definition, "cpu", false, 0, progress, streaming))
	pid := e.process.Process.Pid
	b, err := os.ReadFile(filepath.Join(root, "runtime", "server.json"))
	must(t, err)
	var config struct {
		Threads, Device int
		Idle            int `json:"idle_unload_ms"`
		Models          []struct {
			Mode    string
			Session map[string]string `json:"session_options"`
		}
	}
	must(t, json.Unmarshal(b, &config))
	m := config.Models[0]
	if config.Threads != 3 || config.Device != 2 || config.Idle != 45000 || m.Mode != "streaming" || m.Session["index_tts2.speaker_cache_slots"] != "0" || m.Session["index_tts2.mem_saver"] != "true" || m.Session["kokoro_tts.weight_context_mb"] != "" {
		t.Fatal(string(b))
	}
	must(t, e.start(ctx, bin, path, definition, "cpu", false, 0, progress, streaming))
	if e.process.Process.Pid != pid {
		t.Fatal("相同设置应复用模型及缓存")
	}
	e.Configure(&schema.EngineSettings{Threads: 4, Device: 2, IdleUnloadSeconds: &idle, Session: settings.Session})
	must(t, e.start(ctx, bin, path, definition, "cpu", false, 0, progress, streaming))
	if e.process.Process.Pid == pid {
		t.Fatal("硬件选项变化后应重启引擎")
	}
	pid = e.process.Process.Pid
	must(t, e.start(ctx, bin, path, definition, "cpu", false, 0, progress))
	if e.process.Process.Pid == pid {
		t.Fatal("流式与离线切换后应重启引擎")
	}
}

// Fish S2 Pro 默认分窗解码；用户设过的值优先，内核没声明这个参数时不传。
func TestFishCodecWindowDefault(t *testing.T) {
	root := t.TempDir()
	s, err := store.New(root)
	must(t, err)
	defer s.Close()
	e := New(root)
	defer e.Stop()
	path := filepath.Join(root, "model.gguf")
	must(t, os.WriteFile(path, []byte("fixture"), 0600))
	bin, err := os.Executable()
	must(t, err)
	link := filepath.Join(root, "engine", filepath.Base(bin))
	must(t, os.MkdirAll(filepath.Join(root, "engine", "model_specs"), 0700))
	if err = os.Symlink(bin, link); err != nil {
		t.Skip("这个系统不允许建符号链接")
	}
	definition, err := catalog.Lookup("fish-s2-pro-q8")
	must(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	window := func() string {
		t.Helper()
		must(t, e.start(ctx, link, path, definition, "cpu", false, 0, func(msg.Code, msg.Params) {}))
		b, err := os.ReadFile(filepath.Join(root, "runtime", "server.json"))
		must(t, err)
		var config struct {
			Models []struct {
				Session map[string]string `json:"session_options"`
			}
		}
		must(t, json.Unmarshal(b, &config))
		return config.Models[0].Session["fish_audio.codec_window_frames"]
	}
	if got := window(); got != "" {
		t.Fatalf("旧内核不应收到分窗参数：%q", got)
	}
	must(t, os.WriteFile(filepath.Join(root, "engine", "model_specs", "fish_audio.json"), []byte(`{"options":{"session":[{"name":"codec_window_frames"}]}}`), 0600))
	if got := window(); got != "32" {
		t.Fatalf("默认应分窗：%q", got)
	}
	e.Configure(&schema.EngineSettings{Session: map[string]any{"fish_audio.codec_window_frames": float64(0)}})
	if got := window(); got != "0" {
		t.Fatalf("用户设置应优先：%q", got)
	}
}
