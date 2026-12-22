// Package workbench 是应用服务层：编排作品、素材、角色、模型、运行时与生成。
// 方法可被并发调用：短事务由编辑锁串行化，后台操作（下载、安装、推理）同一时间只运行一个。
package workbench

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"
	"yovoice/internal/assistant"
	"yovoice/internal/diag"
	"yovoice/internal/download"
	"yovoice/internal/engine"
	"yovoice/internal/msg"
	"yovoice/internal/schema"
	"yovoice/internal/store"
)

type Workbench struct {
	Store            *store.Store
	audioMu          sync.Mutex
	audioSubscribers map[uint64]*audioSubscription
	audioNext        uint64
	// edit 串行化“读取状态 → 校验引用 → 写入”的短事务，避免并发调用使引用检查失效；
	// 持有期间不执行转码、下载或推理等耗时操作。锁顺序：先 edit 后 mu。
	edit sync.Mutex
	// mu 保护后台操作的取消函数与完成通道。
	// cancel/done 是占用推理引擎的主操作（生成、内核安装、迁移）；installCancel/installDone 是模型下载与导入，
	// 二者互不阻塞，下载大模型时仍可用已安装的模型生成。
	mu            sync.Mutex
	cancel        context.CancelFunc
	done          chan struct{}
	installCancel context.CancelFunc
	installDone   chan struct{}
	// downloadQueue 是本次会话里排队的模型下载，按加入顺序在前一个下载结束后开始。
	downloadQueue []queuedDownload
	closed        bool
	closeOnce     sync.Once
	engine        *engine.Engine
	client        *http.Client
	// kokoro 串行化 Kokoro 发音库的安装。
	kokoro sync.Mutex
	// bundled 记录随安装包分发的内核，键为后端；启动时登记，之后只读。
	bundled         map[string]bundledRuntime
	ai              aiState
	chat            chatState
	community       communityState
	assistant       *assistant.Manager
	pendingDataPath string
}

func New(root string) (*Workbench, error) {
	s, e := store.New(root)
	if e != nil {
		return nil, e
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = func(req *http.Request) (*url.URL, error) {
		preferences := s.Read().Preferences
		if (preferences.ProxyEnabled == nil && preferences.ProxyURL == "") || (preferences.ProxyEnabled != nil && !*preferences.ProxyEnabled) {
			return nil, nil
		}
		return download.Proxy(req, preferences.ProxyURL)
	}
	w := &Workbench{Store: s, engine: engine.New(root), client: &http.Client{Transport: transport}, bundled: map[string]bundledRuntime{}}
	// 内核报告的显存只随状态广播，界面据此提醒所选模型装不下。
	w.engine.OnGPU(func(g schema.GPUMemory) { _ = w.Store.Update(func(s *schema.State) { s.GPU = &g }, false) })
	w.assistant = assistant.New(root, assistant.Options{Tools: assistantTools, NewServer: w.newAssistantServer})
	w.engine.Configure(s.Read().Preferences.Engine)
	// 先找回已解压的内核再清理，避免把仍可使用的 GPU 内核当作残留删除。
	if e = w.importLegacyPrivate(); e != nil {
		s.Close()
		return nil, e
	}
	if e = w.adoptRuntimes(); e != nil {
		s.Close()
		return nil, e
	}
	if e = w.RefreshRuntimeCapabilities(); e != nil {
		s.Close()
		return nil, e
	}
	w.removeStale()
	w.restoreCommunity()
	return w, nil
}

// 前台命令由服务串行调度，耗时操作独立运行，状态通过 Store 广播。
func (w *Workbench) begin(kind string, code msg.Code, params msg.Params, modelID *string, action func(context.Context) error, requestIDs ...string) error {
	_, err := w.start(kind, code, params, modelID, action, requestIDs...)
	return err
}

// installKind 判断操作是否属于模型安装：下载只写模型目录，不占用推理引擎。
func installKind(kind string) bool { return kind == "download" }

// activitySlot 返回操作在状态中的位置。
func activitySlot(s *schema.State, kind string) **schema.Activity {
	if installKind(kind) {
		return &s.ModelActivity
	}
	return &s.Activity
}

// slot 返回操作所用的取消函数与完成通道，调用方须持有 mu。
func (w *Workbench) slot(kind string) (*context.CancelFunc, *chan struct{}) {
	if installKind(kind) {
		return &w.installCancel, &w.installDone
	}
	return &w.cancel, &w.done
}

// start 启动后台操作并返回本次操作的完成通道，调用方据此等待，不会误等后续操作。
func (w *Workbench) start(kind string, code msg.Code, params msg.Params, modelID *string, action func(context.Context) error, requestIDs ...string) (<-chan struct{}, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.startLocked(kind, code, params, modelID, action, nil, requestIDs...)
}

// startLocked 将任务和其进度入口在同一次状态提交中写入。
func (w *Workbench) startLocked(kind string, code msg.Code, params msg.Params, modelID *string, action func(context.Context) error, initialize func(*schema.State), requestIDs ...string) (<-chan struct{}, error) {
	slotCancel, slotDone := w.slot(kind)
	if w.closed || *slotCancel != nil || (kind == "import" && w.installCancel != nil) {
		return nil, msg.Err(msg.ErrBusy, nil)
	}
	// 数据目录迁移期间模型目录也在复制，此时开始下载会把文件写进即将废弃的旧目录。
	if installKind(kind) && w.cancel != nil {
		if a := w.Store.Read().Activity; a != nil && (a.Kind == "relocate" || a.Kind == "import") {
			return nil, msg.Err(msg.ErrBusy, nil)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	if e := w.Store.Update(func(s *schema.State) {
		requestID := ""
		if len(requestIDs) > 0 {
			requestID = requestIDs[0]
		}
		a := &schema.Activity{RequestID: requestID, Kind: kind, Code: code, Params: params, Status: "running", ModelID: modelID, StartedAt: time.Now().UTC()}
		if len(requestIDs) > 1 {
			if requestID == "" {
				a.ProjectID = requestIDs[1]
			} else {
				a.CharacterID = requestIDs[1]
			}
		}
		*activitySlot(s, kind) = a
		if initialize != nil {
			initialize(s)
		}
	}, true); e != nil {
		cancel()
		return nil, e
	}
	operationID := schema.NewID()
	started := time.Now()
	fields := []any{"operation_id", operationID, "kind", kind, "model_id", schema.Deref(modelID), "related_ids", requestIDs}
	diag.Log(w.Store.Root, "operation.started", fields...)
	*slotCancel = cancel
	done := make(chan struct{})
	*slotDone = done
	go func() {
		defer close(done)
		defer cancel()
		err := diag.Catch(w.Store.Root, "operation", func() error { return action(ctx) })
		if kind == "generate" && len(requestIDs) > 1 {
			finish, stop := context.WithTimeout(context.Background(), 500*time.Millisecond)
			_ = w.publishAudio(finish, AudioEvent{Event: "audio-request-end", ProjectID: requestIDs[1], Cancelled: err != nil})
			stop()
		}
		status := "completed"
		if errors.Is(err, context.Canceled) {
			status = "cancelled"
		} else if err != nil {
			status = "failed"
		}
		diag.Log(w.Store.Root, "operation.finished", append(fields, "status", status, "elapsed_ms", time.Since(started).Milliseconds(), "error", diag.Error(err))...)
		if err != nil && !errors.Is(err, context.Canceled) {
			_ = os.WriteFile(filepath.Join(w.Store.Root, "logs", "last-error.txt"), []byte(err.Error()), 0600)
		}
		w.mu.Lock()
		defer w.mu.Unlock()
		update := func(s *schema.State) {
			a := *activitySlot(s, kind)
			if a == nil {
				return
			}
			if err == nil {
				a.Code = msg.ActivityCompleted
				a.Params = nil
				a.Status = "completed"
				a.ErrorCode = nil
				a.ErrorParams = nil
			} else if errors.Is(err, context.Canceled) {
				a.Status = "cancelled"
				a.Code = msg.ActivityCancelled
				a.Params = nil
				if kind == "download" {
					a.Code = msg.ActivityPaused
				}
				a.ErrorCode = nil
				a.ErrorParams = nil
			} else {
				a.Status = "failed"
				a.Code = msg.ActivityFailed
				a.Params = nil
				if ce, ok := msg.Classify(err).(*msg.CallError); ok && ce != nil {
					a.ErrorCode = &ce.Code
					a.ErrorParams = ce.Params
				} else {
					code := msg.ErrUnknown
					a.ErrorCode = &code
					a.ErrorParams = msg.Params{"detail": err.Error()}
				}
			}
			if kind == "download" && modelID != nil {
				if job, ok := s.ModelDownloads[*modelID]; ok {
					job.Status = a.Status
					if a.Status == "cancelled" {
						job.Status = "paused"
					}
					job.Received, job.Total = a.Received, a.Total
					s.ModelDownloads[*modelID] = job
				}
			}
		}
		if e := w.Store.Update(update, true); e != nil {
			_ = w.Store.Update(func(s *schema.State) {
				update(s)
				if a := *activitySlot(s, kind); a != nil {
					a.Status = "failed"
					code, params := msg.ErrStateSaveFailed, msg.Params{"detail": e.Error()}
					if ce, ok := msg.Classify(e).(*msg.CallError); ok {
						code, params = ce.Code, ce.Params
					}
					a.ErrorCode = &code
					a.ErrorParams = params
				}
			}, false)
		}
		*slotCancel = nil
		// 一个下载结束（完成、失败或暂停）后接着开始排队的下一个。
		if kind == "download" {
			w.startQueuedDownloadLocked()
		}
	}()
	return done, nil
}

// Done 返回当前操作的完成信号；没有进行中的操作时返回已关闭的通道。
func (w *Workbench) Done() <-chan struct{} {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.done == nil {
		closed := make(chan struct{})
		close(closed)
		return closed
	}
	return w.done
}

func (w *Workbench) Cancel() {
	diag.Log(w.Store.Root, "operation.cancel_requested")
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.cancel != nil {
		w.cancel()
	}
}

// cancelOperation 只取消 done 对应的那次主操作；它已结束、换成了其他操作（例如界面随后开始的生成）时不做任何事。
func (w *Workbench) cancelOperation(done <-chan struct{}) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.cancel != nil && w.done != nil && (<-chan struct{})(w.done) == done {
		w.cancel()
	}
}

// CancelModel 暂停当前模型下载，供服务退出和非界面调用使用。
func (w *Workbench) CancelModel() {
	diag.Log(w.Store.Root, "model.cancel_requested")
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.installCancel != nil {
		w.installCancel()
	}
}
func (w *Workbench) Close() {
	w.closeOnce.Do(func() {
		diag.Log(w.Store.Root, "service.stopping")
		defer diag.Log(w.Store.Root, "service.stopped")
		w.mu.Lock()
		w.closed = true
		for _, cancel := range []context.CancelFunc{w.cancel, w.installCancel} {
			if cancel != nil {
				cancel()
			}
		}
		done, installDone := w.done, w.installDone
		w.mu.Unlock()
		for _, ch := range []chan struct{}{done, installDone} {
			if ch != nil {
				<-ch
			}
		}
		w.stopAI()
		w.stopChat()
		w.stopCommunity()
		w.assistant.Stop()
		w.engine.Stop()
		w.client.CloseIdleConnections()
		if e := w.Store.Close(); e != nil {
			diag.Log(w.Store.Root, "state.close_failed", "error", diag.Error(e))
		}
	})
}

func (w *Workbench) progress(code msg.Code, params msg.Params, received, total int64) {
	w.progressOf("generate", code, params, received, total)
}

// progressOf 更新指定类别操作的进度，仅在内存中广播。
func (w *Workbench) progressOf(kind string, code msg.Code, params msg.Params, received, total int64) {
	_ = w.Store.Update(func(s *schema.State) {
		if a := *activitySlot(s, kind); a != nil {
			a.Code = code
			a.Params = params
			a.Received = received
			a.Total = total
		}
	}, false)
}

// installing 判断某个模型是否正在下载或导入；正在替换文件的模型不能同时用于生成。
func installing(s schema.State, id string) bool {
	a := s.ModelActivity
	return a != nil && a.Status == "running" && a.ModelID != nil && *a.ModelID == id
}
