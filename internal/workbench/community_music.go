package workbench

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"slices"
	"strings"
	"yovoice/internal/community"
	"yovoice/internal/msg"
	"yovoice/internal/schema"
)

// communityVisitorKey 是本机访客标识在私有设置里的键：喜欢和播放计数按它去重，不需要登录。
const communityVisitorKey = "community-visitor"

// CommunitySongsRequest 是社区音乐页的筛选条件。Mine 为真时只看自己公开的歌（要先登录），
// 这时标签和搜索在本机筛选。
type CommunitySongsRequest struct {
	Sort   string `json:"sort"`
	Tag    string `json:"tag"`
	Search string `json:"search"`
	Page   int    `json:"page"`
	Mine   bool   `json:"mine"`
}

// CommunitySong 是界面里的一首社区歌曲；Audio 是本机服务代理的试听地址，签名地址不交给界面。
type CommunitySong struct {
	community.Work
	Audio string `json:"audio"`
}

// CommunitySongPage 是一页歌曲和总数。
type CommunitySongPage struct {
	Items []CommunitySong `json:"items"`
	Total int64           `json:"total"`
}

// communitySongsPageSize 是社区音乐页每次加载的歌曲数。
const communitySongsPageSize = 24

// communityVisitor 返回本机的访客标识，第一次用时生成并保存。
func (w *Workbench) communityVisitor() (string, error) {
	var id string
	if ok, e := w.Store.Private(communityVisitorKey, &id); e != nil {
		return "", e
	} else if ok && len(id) >= 16 {
		return id, nil
	}
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	id = "app-" + hex.EncodeToString(b)
	return id, w.Store.SetPrivate(communityVisitorKey, id)
}

// communityBrowser 返回带访客标识和登录令牌的客户端。
func (w *Workbench) communityBrowser() (*community.Client, error) {
	client, e := w.communityClient(false)
	if e != nil {
		return nil, e
	}
	if client.Visitor, e = w.communityVisitor(); e != nil {
		return nil, e
	}
	return client, nil
}

// rememberSongs 记下作品的试听地址并换成本机代理地址。
func (w *Workbench) rememberSongs(works []community.Work) []CommunitySong {
	w.community.mu.Lock()
	defer w.community.mu.Unlock()
	if w.community.previews == nil || len(w.community.previews) > 2000 {
		w.community.previews = map[string]string{}
	}
	songs := make([]CommunitySong, 0, len(works))
	for _, work := range works {
		if work.PreviewURL != "" {
			w.community.previews[work.ID] = work.PreviewURL
		}
		work.PreviewURL = ""
		songs = append(songs, CommunitySong{Work: work, Audio: "/community-audio/" + work.ID})
	}
	return songs
}

// CommunitySongs 列出社区里公开的歌曲，或者自己公开的歌曲。
func (w *Workbench) CommunitySongs(ctx context.Context, r CommunitySongsRequest) (CommunitySongPage, error) {
	if r.Mine {
		client, e := w.communityClient(true)
		if e != nil {
			return CommunitySongPage{}, e
		}
		works, e := client.MyWorks(ctx)
		if e != nil {
			return CommunitySongPage{}, w.communityExpired(e)
		}
		search := strings.ToLower(strings.TrimSpace(r.Search))
		works = slices.DeleteFunc(works, func(work community.Work) bool {
			if work.Kind != "song" || work.Status != "published" {
				return true
			}
			if r.Tag != "" && !slices.Contains(work.Tags, r.Tag) {
				return true
			}
			return search != "" && !strings.Contains(strings.ToLower(work.Title+" "+work.Description+" "+strings.Join(work.Tags, " ")), search)
		})
		if r.Sort == "hot" {
			slices.SortStableFunc(works, func(a, b community.Work) int {
				return cmp.Compare(b.LikeCount*3+b.PlayCount, a.LikeCount*3+a.PlayCount)
			})
		}
		return CommunitySongPage{Items: w.rememberSongs(works), Total: int64(len(works))}, nil
	}
	client, e := w.communityBrowser()
	if e != nil {
		return CommunitySongPage{}, e
	}
	sort := r.Sort
	if sort != "hot" {
		sort = "new"
	}
	page, e := client.Works(ctx, community.Query{Kind: "song", Tag: schema.Clip(r.Tag, 40), Search: schema.Clip(r.Search, 40), Sort: sort, Page: max(1, r.Page), Size: communitySongsPageSize})
	if e != nil {
		return CommunitySongPage{}, e
	}
	return CommunitySongPage{Items: w.rememberSongs(page.Items), Total: page.Total}, nil
}

// validWorkID 检查作品 ID 是 UUID 的样子，免得拼进请求路径。
func validWorkID(id string) bool {
	return len(id) == 36 && schema.ValidID(strings.ReplaceAll(id, "-", ""))
}

// CommunitySong 读取一首歌的详情，带对齐过的歌词。
func (w *Workbench) CommunitySong(ctx context.Context, id string) (CommunitySong, error) {
	if !validWorkID(id) {
		return CommunitySong{}, msg.Err(msg.ErrRequestInvalid, nil)
	}
	client, e := w.communityBrowser()
	if e != nil {
		return CommunitySong{}, e
	}
	work, e := client.Work(ctx, id)
	if e != nil {
		return CommunitySong{}, e
	}
	return w.rememberSongs([]community.Work{work})[0], nil
}

// CommunityPlayed 记一次播放；界面在一首歌放了一会儿以后调用。
func (w *Workbench) CommunityPlayed(ctx context.Context, id string) error {
	if !validWorkID(id) {
		return msg.Err(msg.ErrRequestInvalid, nil)
	}
	client, e := w.communityBrowser()
	if e != nil {
		return e
	}
	return client.Play(ctx, id)
}

// CommunityLike 喜欢或取消喜欢一首歌，返回最新的喜欢数。
func (w *Workbench) CommunityLike(ctx context.Context, id string, on bool) (int64, error) {
	if !validWorkID(id) {
		return 0, msg.Err(msg.ErrRequestInvalid, nil)
	}
	client, e := w.communityBrowser()
	if e != nil {
		return 0, e
	}
	return client.Like(ctx, id, on)
}

// CommunityLikes 返回本机喜欢过的作品。
func (w *Workbench) CommunityLikes(ctx context.Context) ([]string, error) {
	client, e := w.communityBrowser()
	if e != nil {
		return nil, e
	}
	likes, e := client.Likes(ctx)
	if likes == nil {
		likes = []string{}
	}
	return likes, e
}

// CommunityAudio 代理一首歌的试听文件：转发 Range，签名地址过期（403）时重新取一次详情再试。
// 调用方负责关闭返回的 Body。
func (w *Workbench) CommunityAudio(ctx context.Context, id, byteRange string) (*http.Response, error) {
	if !validWorkID(id) {
		return nil, msg.Err(msg.ErrRequestInvalid, nil)
	}
	fetch := func(url string) (*http.Response, error) {
		req, e := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if e != nil {
			return nil, e
		}
		if byteRange != "" {
			req.Header.Set("Range", byteRange)
		}
		return w.client.Do(req)
	}
	w.community.mu.Lock()
	url := w.community.previews[id]
	w.community.mu.Unlock()
	if url != "" {
		resp, e := fetch(url)
		if e != nil || resp.StatusCode != http.StatusForbidden {
			return resp, e
		}
		resp.Body.Close()
	}
	if _, e := w.CommunitySong(ctx, id); e != nil {
		return nil, e
	}
	w.community.mu.Lock()
	url = w.community.previews[id]
	w.community.mu.Unlock()
	if url == "" {
		return nil, msg.Err(msg.ErrCommunityNotFound, nil)
	}
	return fetch(url)
}
