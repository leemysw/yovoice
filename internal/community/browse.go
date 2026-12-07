package community

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Author 是作品的作者。
type Author struct {
	ID       string `json:"id"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

// Work 是社区里的一件作品，字段与服务端的公开视图一致。
// PreviewURL 是试听文件的签名地址，只给本机服务代理播放用，不交给界面。
type Work struct {
	ID          string      `json:"id"`
	Kind        string      `json:"kind"`
	Status      string      `json:"status"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Tags        []string    `json:"tags"`
	Language    string      `json:"language"`
	Model       string      `json:"model"`
	License     string      `json:"license"`
	Duration    float64     `json:"duration"`
	Gene        string      `json:"gene"`
	CoverSeed   string      `json:"cover_seed"`
	LyricLines  int         `json:"lyric_lines"`
	LikeCount   int64       `json:"like_count"`
	PlayCount   int64       `json:"play_count"`
	UseCount    int64       `json:"use_count"`
	ReviewNote  string      `json:"review_note"`
	PublishedAt *time.Time  `json:"published_at"`
	CreatedAt   time.Time   `json:"created_at"`
	Author      Author      `json:"author"`
	PreviewURL  string      `json:"preview_url,omitempty"`
	Lyrics      []LyricLine `json:"lyrics"`
}

// Query 是公开列表的筛选条件；Sort 为 new 或 hot，Page 从 1 开始。
type Query struct {
	Kind   string
	Tag    string
	Search string
	Sort   string
	Page   int
	Size   int
}

// Page 是一页作品和总数。
type Page struct {
	Items []Work `json:"items"`
	Total int64  `json:"total"`
	Page  int    `json:"page"`
	Size  int    `json:"size"`
}

// Works 按条件列出已公开的作品。
func (c *Client) Works(ctx context.Context, q Query) (Page, error) {
	values := url.Values{}
	for key, value := range map[string]string{"kind": q.Kind, "tag": q.Tag, "q": q.Search, "sort": q.Sort} {
		if value != "" {
			values.Set(key, value)
		}
	}
	if q.Page > 0 {
		values.Set("page", strconv.Itoa(q.Page))
	}
	if q.Size > 0 {
		values.Set("size", strconv.Itoa(q.Size))
	}
	var page Page
	_, e := c.call(ctx, http.MethodGet, "/community/items?"+values.Encode(), nil, &page)
	return page, e
}

// Work 读取一件作品的详情，带对齐过的歌词。
func (c *Client) Work(ctx context.Context, id string) (Work, error) {
	var w Work
	_, e := c.call(ctx, http.MethodGet, "/community/items/"+url.PathEscape(id), nil, &w)
	return w, e
}

// Play 记一次播放，按访客标识去重。
func (c *Client) Play(ctx context.Context, id string) error {
	_, e := c.call(ctx, http.MethodPost, "/community/items/"+url.PathEscape(id)+"/play", struct{}{}, nil)
	return e
}

// Like 以访客身份喜欢（on）或取消喜欢一件作品，返回最新的喜欢数。
func (c *Client) Like(ctx context.Context, id string, on bool) (int64, error) {
	method := http.MethodDelete
	if on {
		method = http.MethodPut
	}
	var reply struct {
		LikeCount int64 `json:"like_count"`
	}
	_, e := c.call(ctx, method, "/community/items/"+url.PathEscape(id)+"/visitor-like", nil, &reply)
	return reply.LikeCount, e
}

// Likes 返回这个访客喜欢过的作品。
func (c *Client) Likes(ctx context.Context) ([]string, error) {
	var reply struct {
		Likes []string `json:"likes"`
	}
	_, e := c.call(ctx, http.MethodGet, "/community/visitor/likes", nil, &reply)
	return reply.Likes, e
}
