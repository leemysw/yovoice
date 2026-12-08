package workbench

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeSongs 模拟社区的公开接口：列表、详情、访客喜欢、播放计数和签名的试听地址。
// 签名地址带版本号，旧版本返回 403，模拟签名过期。
type fakeSongs struct {
	mu       sync.Mutex
	visitors map[string]bool
	likes    map[string]bool
	plays    int
	query    string
	sign     int
}

const songID = "0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b"

func (f *fakeSongs) serve(t *testing.T) *httptest.Server {
	var server *httptest.Server
	audio := bytes.Repeat([]byte("0123456789"), 100)
	work := func() map[string]any {
		return map[string]any{"id": songID, "kind": "song", "status": "published", "title": "夜航", "tags": []string{"city pop"}, "duration": 3.5,
			"like_count": len(f.likes), "play_count": f.plays, "author": map[string]string{"id": "a", "nickname": "小优"},
			"preview_url": server.URL + "/preview/" + songID + "?v=" + string(rune('0'+f.sign))}
	}
	reply := func(w http.ResponseWriter, v any) { _ = json.NewEncoder(w).Encode(v) }
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		visitor := r.Header.Get("X-Visitor")
		if strings.HasPrefix(r.URL.Path, "/community/") {
			if len(visitor) < 16 {
				w.WriteHeader(400)
				reply(w, map[string]string{"code": "visitor_required", "message": "缺少访客标识"})
				return
			}
			f.visitors[visitor] = true
		}
		switch {
		case r.URL.Path == "/community/items":
			f.query = r.URL.RawQuery
			reply(w, map[string]any{"items": []any{work()}, "total": 1})
		case r.URL.Path == "/community/items/"+songID:
			// 每次取详情都重新签一次名。
			f.sign++
			item := work()
			item["lyrics"] = []map[string]any{{"start": 0, "end": 2, "text": "风从海上来"}}
			reply(w, item)
		case r.URL.Path == "/community/items/"+songID+"/visitor-like":
			f.likes[visitor] = r.Method == http.MethodPut
			if r.Method != http.MethodPut {
				delete(f.likes, visitor)
			}
			reply(w, map[string]any{"like_count": len(f.likes)})
		case r.URL.Path == "/community/visitor/likes":
			likes := []string{}
			if f.likes[visitor] {
				likes = append(likes, songID)
			}
			reply(w, map[string]any{"likes": likes})
		case r.URL.Path == "/community/items/"+songID+"/play":
			f.plays++
			reply(w, map[string]bool{"ok": true})
		case r.URL.Path == "/preview/"+songID:
			if r.URL.Query().Get("v") != string(rune('0'+f.sign)) {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			w.Header().Set("Content-Type", "audio/mp4")
			http.ServeContent(w, r, "preview.m4a", time.Time{}, bytes.NewReader(audio))
		default:
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func TestCommunitySongs(t *testing.T) {
	fake := &fakeSongs{visitors: map[string]bool{}, likes: map[string]bool{}}
	t.Setenv("YOVOICE_COMMUNITY_API", fake.serve(t).URL)
	w, err := New(t.TempDir())
	must(t, err)
	ctx := context.Background()

	page, err := w.CommunitySongs(ctx, CommunitySongsRequest{Sort: "hot", Tag: "city pop", Search: "夜"})
	must(t, err)
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].Audio != "/community-audio/"+songID {
		t.Fatalf("列表不对：%+v", page)
	}
	// 签名地址只留在本机，不交给界面。
	if b, _ := json.Marshal(page); strings.Contains(string(b), "preview") {
		t.Fatal("界面拿到了签名地址：", string(b))
	}
	if !strings.Contains(fake.query, "kind=song") || !strings.Contains(fake.query, "sort=hot") || !strings.Contains(fake.query, "tag=city+pop") {
		t.Fatal("筛选条件没有带上：", fake.query)
	}

	// 喜欢和播放计数用同一个本机访客标识，重启后不变。
	count, err := w.CommunityLike(ctx, songID, true)
	must(t, err)
	likes, err := w.CommunityLikes(ctx)
	must(t, err)
	if count != 1 || len(likes) != 1 || likes[0] != songID {
		t.Fatal("喜欢没有记上：", count, likes)
	}
	must(t, w.CommunityPlayed(ctx, songID))
	if len(fake.visitors) != 1 || fake.plays != 1 {
		t.Fatal("访客标识不一致或播放没有记上：", fake.visitors, fake.plays)
	}
	if count, err = w.CommunityLike(ctx, songID, false); err != nil || count != 0 {
		t.Fatal("取消喜欢失败：", count, err)
	}

	// 试听经本机代理：转发 Range；列表里的签名过期时重新取详情再试。
	fake.mu.Lock()
	fake.sign++
	fake.mu.Unlock()
	resp, err := w.CommunityAudio(ctx, songID, "bytes=10-19")
	must(t, err)
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent || string(body) != "0123456789" || resp.Header.Get("Content-Range") != "bytes 10-19/1000" {
		t.Fatal("代理的 Range 不对：", resp.StatusCode, string(body), resp.Header.Get("Content-Range"))
	}

	song, err := w.CommunitySong(ctx, songID)
	must(t, err)
	if len(song.Lyrics) != 1 || song.Lyrics[0].Text != "风从海上来" {
		t.Fatal("详情没有歌词：", song.Lyrics)
	}
	if _, err = w.CommunitySong(ctx, "../items"); err == nil {
		t.Fatal("非法的作品 ID 应该被拒绝")
	}
	// 只看自己的分享要先登录。
	if _, err = w.CommunitySongs(ctx, CommunitySongsRequest{Mine: true}); err == nil {
		t.Fatal("没登录时不能看自己的分享")
	}
}
