package workbench

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// 社区试听的本机缓存：完整听过一次的歌存在 downloads/community-audio，下次播放、拖动和唱机刻纹都读本机文件，不再下载。
// 文件按作品 ID 命名（发布后的试听不会变），计入设置里的「缓存」；总量超过上限时先删最久没播放的。
const (
	communityAudioDir   = "community-audio"
	communityAudioLimit = 512 << 20
	// communityAudioMax 是单首试听的上限，超过就不缓存，照常走代理。
	communityAudioMax = 64 << 20
)

// audioFlight 是一次进行中的缓存下载，done 关闭后 path / err 可读。
type audioFlight struct {
	done chan struct{}
	path string
	err  error
}

func (w *Workbench) communityAudioCache() string {
	return filepath.Join(w.Store.Root, "downloads", communityAudioDir)
}

// CachedCommunityAudio 返回已缓存的试听文件。只认这次列出过的歌：下架的歌不会再出现在列表里，缓存也就不再播放。
// 命中时刷新修改时间，淘汰按它判断谁最久没播放。
func (w *Workbench) CachedCommunityAudio(id string) (string, bool) {
	if !validWorkID(id) {
		return "", false
	}
	w.community.mu.Lock()
	_, listed := w.community.previews[id]
	w.community.mu.Unlock()
	path := filepath.Join(w.communityAudioCache(), id)
	if info, e := os.Stat(path); !listed || e != nil || !info.Mode().IsRegular() {
		return "", false
	}
	now := time.Now()
	_ = os.Chtimes(path, now, now)
	return path, true
}

// CacheCommunityAudio 把一首歌的试听完整存进本机缓存并返回文件路径。下载不跟着请求取消：
// 页面换歌或拖动时会断开连接，已经下了一半的文件照样下完存好。ctx 只决定这次调用等多久。
func (w *Workbench) CacheCommunityAudio(ctx context.Context, id string) (string, error) {
	if path, ok := w.CachedCommunityAudio(id); ok {
		return path, nil
	}
	if !validWorkID(id) {
		return "", fmt.Errorf("invalid work id")
	}
	w.community.mu.Lock()
	flight := w.community.caching[id]
	if flight == nil {
		if w.community.caching == nil {
			w.community.caching = map[string]*audioFlight{}
		}
		flight = &audioFlight{done: make(chan struct{})}
		w.community.caching[id] = flight
		go func() {
			download, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Minute)
			defer cancel()
			flight.path, flight.err = w.downloadCommunityAudio(download, id)
			w.community.mu.Lock()
			delete(w.community.caching, id)
			w.community.mu.Unlock()
			close(flight.done)
		}()
	}
	w.community.mu.Unlock()
	select {
	case <-flight.done:
		return flight.path, flight.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// downloadCommunityAudio 下载完整的试听，先写临时文件，长度对上了再改名放进缓存，然后按上限淘汰旧的。
func (w *Workbench) downloadCommunityAudio(ctx context.Context, id string) (string, error) {
	resp, e := w.CommunityAudio(ctx, id, "")
	if e != nil {
		return "", e
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("community audio: %s", resp.Status)
	}
	if resp.ContentLength > communityAudioMax {
		return "", fmt.Errorf("community audio too large: %d", resp.ContentLength)
	}
	dir := w.communityAudioCache()
	if e = os.MkdirAll(dir, 0o755); e != nil {
		return "", e
	}
	file, e := os.CreateTemp(dir, ".tmp-*")
	if e != nil {
		return "", e
	}
	n, e := io.Copy(file, io.LimitReader(resp.Body, communityAudioMax+1))
	if closeErr := file.Close(); e == nil {
		e = closeErr
	}
	if e == nil && (n > communityAudioMax || (resp.ContentLength >= 0 && n != resp.ContentLength)) {
		e = fmt.Errorf("community audio: got %d bytes, want %d", n, resp.ContentLength)
	}
	path := filepath.Join(dir, id)
	if e == nil {
		e = os.Rename(file.Name(), path)
	}
	if e != nil {
		_ = os.Remove(file.Name())
		return "", e
	}
	pruneCommunityAudio(dir, communityAudioLimit)
	return path, nil
}

// pruneCommunityAudio 在缓存总量超过 limit 时从最久没播放的删起；下载中的临时文件不动。
func pruneCommunityAudio(dir string, limit int64) {
	entries, e := os.ReadDir(dir)
	if e != nil {
		return
	}
	type cached struct {
		path string
		size int64
		used time.Time
	}
	var files []cached
	var total int64
	for _, entry := range entries {
		info, e := entry.Info()
		if e != nil || !info.Mode().IsRegular() || entry.Name()[0] == '.' {
			continue
		}
		files = append(files, cached{filepath.Join(dir, entry.Name()), info.Size(), info.ModTime()})
		total += info.Size()
	}
	slices.SortFunc(files, func(a, b cached) int { return cmp.Compare(a.used.UnixNano(), b.used.UnixNano()) })
	for _, file := range files {
		if total <= limit {
			return
		}
		if os.Remove(file.path) == nil {
			total -= file.size
		}
	}
}
