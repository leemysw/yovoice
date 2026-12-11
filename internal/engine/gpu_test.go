package engine

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"yovoice/internal/schema"
)

// 显存行可能被拆成几次写入；只取所选显卡，日志原样保留，记录写入文件后新进程也能读到。
func TestGPUWatch(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"runtime", "logs"} {
		must(t, os.MkdirAll(filepath.Join(root, dir), 0700))
	}
	e := New(root)
	var notified []schema.GPUMemory
	e.OnGPU(func(g schema.GPUMemory) { notified = append(notified, g) })
	var log bytes.Buffer
	w := e.watchGPU(&log, "cuda13", 1, 10<<30)
	lines := "ggml_cuda_init: found 2 CUDA devices (Total VRAM: 34815 MiB):\n" +
		"  Device 0: NVIDIA GeForce RTX 4090, compute capability 8.9, VMM: yes, VRAM: 24576 MiB\n" +
		"  Device 1: NVIDIA GeForce RTX 3080, compute capability 8.6, VMM: yes, VRAM: 10239 MiB\n" +
		"load_backend: loaded CUDA backend\n"
	for _, part := range []string{lines[:70], lines[70:150], lines[150:]} {
		_, err := w.Write([]byte(part))
		must(t, err)
	}
	if log.String() != lines {
		t.Fatalf("日志被改动：%q", log.String())
	}
	want := schema.GPUMemory{Backend: "cuda13", Device: 1, Bytes: 10239 << 20}
	if len(notified) != 1 || notified[0] != want {
		t.Fatalf("显存记录 %+v，应为 %+v", notified, want)
	}
	if g := New(root).GPU(); g == nil || *g != want {
		t.Fatalf("重新打开后读到 %+v", g)
	}
	if New(root).watchGPU(&log, "vulkan", 0, 0) != &log {
		t.Fatal("非 CUDA 后端不应包装输出")
	}
}
