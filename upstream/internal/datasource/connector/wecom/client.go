package wecom

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// httpDoer 抽象 HTTP 执行（生产 http.Client，测试可替换）。
type httpDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// tokenManager 缓存 access_token，到期前 5 分钟刷新；失效错误（40014/42001）强制重取一次。
// 按 corpid 区分缓存，Connector 级共享以跨同步复用。
type tokenManager struct {
	mu      sync.Mutex
	corpid  string
	token   string
	expires time.Time
}

var errcodeRetryable = map[int]bool{
	-1:    true, // 系统繁忙
	45009: true, // 接口调用超过频率限制
	45011: true, // 接口调用超过频率限制（另一码）
	41050: true, // 调用太频繁
}

var errcodeTokenInvalid = map[int]bool{
	40014: true, // invalid access_token
	42001: true, // access_token expired
}

type apiError struct {
	Errcode int    `json:"errcode"`
	Errmsg  string `json:"errmsg"`
}

func (e *apiError) Error() string { return fmt.Sprintf("wecom api errcode=%d errmsg=%s", e.Errcode, e.Errmsg) }

type client struct {
	cfg  config
	http httpDoer
	tm   *tokenManager // 共享缓存（Connector 注入），nil 时自建
}

func newClient(cfg config) *client {
	return &client{cfg: cfg, http: &http.Client{Timeout: 60 * time.Second}}
}

func (c *client) tokenMgr() *tokenManager {
	if c.tm == nil {
		c.tm = &tokenManager{}
	}
	return c.tm
}

// getToken 获取并缓存 access_token（force 强制重取）。
func (c *client) getToken(ctx context.Context, force bool) (string, error) {
	tm := c.tokenMgr()
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if tm.corpid != "" && tm.corpid != c.cfg.corpid {
		tm.token, tm.expires = "", time.Time{} // 不同应用隔离缓存
	}
	if !force && tm.token != "" && time.Now().Before(tm.expires.Add(-5*time.Minute)) {
		return tm.token, nil
	}
	u := fmt.Sprintf("%s/cgi-bin/gettoken?corpid=%s&corpsecret=%s",
		c.cfg.apiBase, url.QueryEscape(c.cfg.corpid), url.QueryEscape(c.cfg.secret))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}
	data, err := c.doRaw(req)
	if err != nil {
		return "", err
	}
	var out struct {
		apiError
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return "", err
	}
	if out.Errcode != 0 {
		return "", fmt.Errorf("gettoken failed: %w", &out.apiError)
	}
	tm.corpid = c.cfg.corpid
	tm.token = out.AccessToken
	tm.expires = time.Now().Add(time.Duration(out.ExpiresIn) * time.Second)
	return tm.token, nil
}

// call 执行需鉴权 API：token 失效自动重取一次；限流/繁忙指数退避（最多 3 次）。
func (c *client) call(ctx context.Context, path string, body any, out any) error {
	backoff := []time.Duration{time.Second, 3 * time.Second, 8 * time.Second}
	var lastErr error
	for attempt := 0; attempt <= len(backoff); attempt++ {
		token, err := c.getToken(ctx, false)
		if err != nil {
			return err
		}
		err = c.callOnce(ctx, path, token, body, out)
		var aerr *apiError
		if err == nil {
			return nil
		}
		if asAPIError(err, &aerr) && errcodeTokenInvalid[aerr.Errcode] && attempt == 0 {
			if _, terr := c.getToken(ctx, true); terr != nil {
				return terr
			}
			continue // token 失效，重取后重试
		}
		if asAPIError(err, &aerr) && errcodeRetryable[aerr.Errcode] && attempt < len(backoff) {
			lastErr = err
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff[attempt]):
			}
			continue
		}
		return err
	}
	return lastErr
}

func asAPIError(err error, target **apiError) bool {
	aerr, ok := err.(*apiError)
	if ok {
		*target = aerr
	}
	return ok
}

func (c *client) callOnce(ctx context.Context, path, token string, body any, out any) error {
	raw, _ := json.Marshal(body)
	u := fmt.Sprintf("%s%s?access_token=%s", c.cfg.apiBase, path, url.QueryEscape(token))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	data, err := c.doRaw(req)
	if err != nil {
		return err
	}
	// 业务错误码统一在此识别（限流退避与 token 失效重试依赖）。
	var head apiError
	if err := json.Unmarshal(data, &head); err == nil && head.Errcode != 0 {
		return &head
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("wecom response decode: %w", err)
	}
	return nil
}

func (c *client) doRaw(req *http.Request) ([]byte, error) {
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, &apiError{Errcode: 45009, Errmsg: "http 429"}
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("wecom http %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 32<<20))
}

// fileList 单页拉取（返回 hasMore/nextStart）。
func (c *client) fileList(ctx context.Context, spaceid, fatherid string, start int) ([]fileEntry, bool, int, error) {
	var out struct {
		apiError
		HasMore   bool `json:"has_more"`
		NextStart int  `json:"next_start"`
		FileList  struct {
			Item []fileEntry `json:"item"`
		} `json:"file_list"`
	}
	reqBody := map[string]any{"spaceid": spaceid, "fatherid": fatherid, "sort_type": 1, "start": start, "limit": 1000}
	if err := c.call(ctx, "/cgi-bin/wedrive/file_list", reqBody, &out); err != nil {
		return nil, false, 0, err
	}
	if out.Errcode != 0 {
		return nil, false, 0, &out.apiError
	}
	return out.FileList.Item, out.HasMore, out.NextStart, nil
}

// fileDownload 获取普通文件临时下载地址（含 cookie）。
func (c *client) fileDownload(ctx context.Context, fileid string) ([]byte, error) {
	var out struct {
		apiError
		DownloadURL string `json:"download_url"`
		CookieName  string `json:"cookie_name"`
		CookieValue string `json:"cookie_value"`
	}
	if err := c.call(ctx, "/cgi-bin/wedrive/file_download", map[string]string{"fileid": fileid}, &out); err != nil {
		return nil, err
	}
	if out.Errcode != 0 {
		return nil, &out.apiError
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, out.DownloadURL, nil)
	if err != nil {
		return nil, err
	}
	if out.CookieName != "" {
		req.AddCookie(&http.Cookie{Name: out.CookieName, Value: out.CookieValue})
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("wecom download http %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 512<<20))
}
