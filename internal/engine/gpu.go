package engine

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"

	"yovoice/internal/catalog"
	"yovoice/internal/diag"
	"yovoice/internal/platform"
	"yovoice/internal/schema"
)

// cudaDevice 匹配 ggml CUDA 后端启动时逐卡打印的显存，例如
// "Device 0: NVIDIA GeForce RTX 3080, compute capability 8.6, VMM: yes, VRAM: 10239 MiB"。
var cudaDevice = regexp.MustCompile(`Device (\d+): .*VRAM: (\d+) MiB`)

func gpuPath(root string) string { return filepath.Join(root, "runtime", "gpu.json") }

// GPU 是推理内核上次启动时报告的显存，没有记录时返回 nil。
// 只有 CUDA 后端会打印显存；Vulkan、Metal 和 CPU 不记录。
func (e *Engine) GPU() *schema.GPUMemory {
	e.gpuMu.Lock()
	defer e.gpuMu.Unlock()
	if e.gpu == nil {
		var g schema.GPUMemory
		if b, err := os.ReadFile(gpuPath(e.root)); err == nil && json.Unmarshal(b, &g) == nil && g.Bytes > 0 {
			e.gpu = &g
		}
	}
	if e.gpu == nil {
		return nil
	}
	g := *e.gpu
	return &g
}

// OnGPU 登记显存变化的回调：界面据此在模型选择处提醒显存不够。
func (e *Engine) OnGPU(f func(schema.GPUMemory)) {
	e.gpuMu.Lock()
	e.onGPU = f
	e.gpuMu.Unlock()
}

// recordGPU 记下当前所用显卡的显存，写入文件供下次启动服务时读取；显存装不下模型时留下诊断记录。
func (e *Engine) recordGPU(g schema.GPUMemory, modelBytes int64) {
	e.gpuMu.Lock()
	changed := e.gpu == nil || *e.gpu != g
	e.gpu = &g
	notify := e.onGPU
	e.gpuMu.Unlock()
	if modelBytes > g.Bytes*85/100 {
		diag.Log(e.root, "engine.gpu_memory_short", "backend", g.Backend, "device", g.Device, "vram_bytes", g.Bytes, "model_bytes", modelBytes)
	}
	if !changed {
		return
	}
	if b, err := json.Marshal(g); err == nil {
		if err = platform.WriteFileAtomic(gpuPath(e.root), b, 0600); err != nil {
			diag.Log(e.root, "engine.gpu_write_failed", "error", diag.Error(err))
		}
	}
	if notify != nil {
		notify(g)
	}
}

// gpuWatch 把推理进程的错误输出原样写入日志，同时找出所用显卡的显存。
type gpuWatch struct {
	out     io.Writer
	device  int
	found   func(bytes int64)
	pending []byte
	done    bool
}

func (w *gpuWatch) Write(p []byte) (int, error) {
	if !w.done {
		w.pending = append(w.pending, p...)
		for {
			i := bytes.IndexByte(w.pending, '\n')
			if i < 0 {
				break
			}
			w.scan(w.pending[:i])
			w.pending = w.pending[i+1:]
		}
		// 显存在启动时就打印；之后的输出不再逐行检查，也不留缓冲。
		if w.done || len(w.pending) > 4096 {
			w.pending = nil
		}
	}
	return w.out.Write(p)
}

func (w *gpuWatch) scan(line []byte) {
	m := cudaDevice.FindSubmatch(line)
	if m == nil {
		return
	}
	device, _ := strconv.Atoi(string(m[1]))
	mib, _ := strconv.ParseInt(string(m[2]), 10, 64)
	if device == w.device && mib > 0 {
		w.done = true
		w.found(mib << 20)
	}
}

// watchGPU 在用 CUDA 推理时包一层错误输出，读到显存后记录；其他后端原样返回。
func (e *Engine) watchGPU(out io.Writer, backend string, device int, modelBytes int64) io.Writer {
	if catalog.ServerBackend(backend) != "cuda" {
		return out
	}
	return &gpuWatch{out: out, device: device, found: func(n int64) {
		e.recordGPU(schema.GPUMemory{Backend: backend, Device: device, Bytes: n}, modelBytes)
	}}
}
