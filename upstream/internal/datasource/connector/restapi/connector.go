package restapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/utils"
)

// Connector 通过 httpClient 延迟创建（测试可注入 httptest 客户端）。
type Connector struct {
	newHTTPClient func() *http.Client
}

var _ datasource.Connector = (*Connector)(nil)

// NewConnector 创建 REST API 连接器；httpClient 为 nil 时使用 SSRF 安全客户端。
func NewConnector(httpClient func() *http.Client) *Connector {
	if httpClient == nil {
		httpClient = func() *http.Client {
			policy := utils.DefaultSSRFSafeHTTPClientConfig()
			policy.Timeout = 60 * time.Second
			policy.SameOriginRedirectsOnly = true // 鉴权头不跨源转发
			return utils.NewSSRFSafeHTTPClient(policy)
		}
	}
	return &Connector{newHTTPClient: httpClient}
}

// Type 返回注册的连接器类型标识。
func (*Connector) Type() string { return "rest-api" }

// Validate 校验配置可达性（执行一次首页拉取）。
func (c *Connector) Validate(ctx context.Context, ds *types.DataSourceConfig) error {
	cfg, err := parseConfig(ds)
	if err != nil {
		return err
	}
	_, _, _, err = c.fetchPage(ctx, cfg, 1, "")
	return err
}

// ListResources 按预置 API 接入，无资源树。
func (*Connector) ListResources(
	_ context.Context, _ *types.DataSourceConfig, _ string,
) ([]types.Resource, error) {
	return nil, nil
}

// ResolveResourceAncestors 平铺，无祖先。
func (*Connector) ResolveResourceAncestors(
	_ context.Context, _ *types.DataSourceConfig, _ []string,
) ([]string, error) {
	return nil, nil
}

type collector struct{ items []types.FetchedItem }

func (h *collector) Emit(_ context.Context, item types.FetchedItem) error {
	h.items = append(h.items, item)
	return nil
}

func (*collector) Checkpoint(context.Context, *types.SyncCursor) error { return nil }

// FetchAll 全量同步（含删除 reconcile）。
func (c *Connector) FetchAll(
	ctx context.Context, ds *types.DataSourceConfig, _ []string,
) ([]types.FetchedItem, error) {
	items, _, err := c.FetchIncremental(ctx, ds, nil)
	return items, err
}

// FetchIncremental 按分页拉取并以指纹跳过未变更条目。
func (c *Connector) FetchIncremental(
	ctx context.Context, ds *types.DataSourceConfig, old *types.SyncCursor,
) ([]types.FetchedItem, *types.SyncCursor, error) {
	cfg, err := parseConfig(ds)
	if err != nil {
		return nil, nil, err
	}
	cur, err := prepareCursor(old, cfg.scope())
	if err != nil {
		return nil, nil, err
	}
	h := &collector{}
	seen := map[string]bool{}
	page, nextCursor := 1, ""
	for {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		entries, hasMore, cursorNext, err := c.fetchPage(ctx, cfg, page, nextCursor)
		if err != nil {
			return nil, nil, err
		}
		for _, entry := range entries {
			id := jsonString(jsonPath(entry, cfg.idField))
			if id == "" {
				continue
			}
			seen[id] = true
			item := c.rowToItem(cfg, cur.Scope, id, entry)
			fp := fingerprint(id, string(item.Content))
			if cur.Files[id] == fp {
				continue
			}
			if err := h.Emit(ctx, item); err != nil {
				return nil, nil, err
			}
			cur.Files[id] = fp
		}
		if !hasMore {
			break
		}
		page++
		if cfg.page.mode == "cursor" {
			if cursorNext == "" || cursorNext == nextCursor {
				break // 游标不再前进，防御死循环
			}
			nextCursor = cursorNext
		}
		if page > 10000 {
			return nil, nil, fmt.Errorf("%w: pagination exceeds 10000 pages", datasource.ErrFetchFailed)
		}
	}
	// 完整遍历后删除 reconcile
	for id := range cur.Files {
		if !seen[id] {
			item := types.FetchedItem{
				ExternalID: externalID(cur.Scope, id), IsDeleted: true,
				Metadata: map[string]string{"channel": "rest_api", "source_type": "rest-api"},
			}
			if err := h.Emit(ctx, item); err != nil {
				return nil, nil, err
			}
			delete(cur.Files, id)
		}
	}
	return h.items, cur.toSyncCursor(), nil
}

// fetchPage 拉取一页，返回条目/是否有下一页/下一游标。
func (c *Connector) fetchPage(
	ctx context.Context, cfg config, page int, cursorValue string,
) ([]map[string]any, bool, string, error) {
	u, err := url.Parse(cfg.baseURL + cfg.path)
	if err != nil {
		return nil, false, "", err
	}
	q := u.Query()
	switch cfg.page.mode {
	case "page":
		q.Set(cfg.page.pageParam, fmt.Sprintf("%d", page))
		q.Set(cfg.page.sizeParam, fmt.Sprintf("%d", cfg.page.size))
	case "cursor":
		q.Set(cfg.page.sizeParam, fmt.Sprintf("%d", cfg.page.size))
		if cursorValue != "" {
			q.Set(cfg.page.cursorParam, cursorValue)
		}
	}
	u.RawQuery = q.Encode()
	var body io.Reader
	if cfg.method == "POST" {
		body = strings.NewReader("{}")
	}
	req, err := http.NewRequestWithContext(ctx, cfg.method, u.String(), body)
	if err != nil {
		return nil, false, "", err
	}
	for k, v := range cfg.headers {
		req.Header.Set(k, v)
	}
	if cfg.method == "POST" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.newHTTPClient().Do(req)
	if err != nil {
		return nil, false, "", fmt.Errorf("%w: %v", datasource.ErrFetchFailed, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, false, "", fmt.Errorf("%w: http %d", datasource.ErrInvalidCredentials, resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, "", fmt.Errorf("%w: http %d", datasource.ErrFetchFailed, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, false, "", err
	}
	var decoded any
	if err := json.Unmarshal(data, &decoded); err != nil {
		return nil, false, "", fmt.Errorf("%w: response is not valid JSON", datasource.ErrFetchFailed)
	}
	rawItems := jsonPath(decoded, cfg.itemsPath)
	list, ok := rawItems.([]any)
	if !ok {
		return nil, false, "", fmt.Errorf("%w: items_path %q is not a JSON array", datasource.ErrFetchFailed, cfg.itemsPath)
	}
	entries := make([]map[string]any, 0, len(list))
	for _, item := range list {
		if m, ok := item.(map[string]any); ok {
			entries = append(entries, m)
		}
	}
	hasMore := false
	cursorNext := ""
	switch cfg.page.mode {
	case "page":
		hasMore = len(entries) >= cfg.page.size && len(entries) > 0
	case "cursor":
		cursorNext = jsonString(jsonPath(decoded, cfg.page.cursorPath))
		hasMore = cursorNext != "" && len(entries) > 0
	}
	return entries, hasMore, cursorNext, nil
}

func (c *Connector) rowToItem(cfg config, scope, id string, entry map[string]any) types.FetchedItem {
	var b strings.Builder
	for _, f := range cfg.contentFields {
		if v := jsonString(jsonPath(entry, f)); v != "" {
			fmt.Fprintf(&b, "## %s\n\n%s\n\n", f, v)
		}
	}
	title := jsonString(jsonPath(entry, cfg.titleField))
	item := types.FetchedItem{
		ExternalID: externalID(scope, id),
		Title:      title, FileName: title + ".md",
		Content:    []byte(b.String()), ContentType: "text/markdown",
		Metadata: map[string]string{
			"channel": "rest_api", "source_type": "rest-api", "row_id": id,
		},
	}
	if v := jsonString(jsonPath(entry, cfg.urlField)); v != "" {
		item.URL = v
	}
	if v := jsonString(jsonPath(entry, cfg.updatedField)); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			item.UpdatedAt = t
		}
	}
	return item
}
