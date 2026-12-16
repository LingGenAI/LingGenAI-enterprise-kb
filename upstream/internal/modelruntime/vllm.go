// vllm.go — vLLM（OpenAI 兼容）运行时实现（T-MODEL-01）。
package modelruntime

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// VLLMRuntime vLLM/OpenAI 兼容运行时（仅探测与健康检查，拉取由 vLLM 部署侧负责）。
type VLLMRuntime struct {
	endpoint Endpoint
	client   *http.Client
	catalog  []ModelRecommendation
}

// NewVLLMRuntime 创建 vLLM 运行时。
func NewVLLMRuntime(baseURL, apiKey string, catalog []ModelRecommendation) *VLLMRuntime {
	return &VLLMRuntime{
		endpoint: Endpoint{Kind: "vllm", BaseURL: baseURL, APIKey: apiKey},
		client:   &http.Client{Timeout: 30 * time.Second},
		catalog:  catalog,
	}
}

// Discover 探测 vLLM 端点（/v1/models 可达即存在）。
func (r *VLLMRuntime) Discover(ctx context.Context) ([]Endpoint, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.endpoint.BaseURL+"/v1/models", nil)
	if err != nil {
		return nil, err
	}
	if r.endpoint.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+r.endpoint.APIKey)
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, nil
	}
	return []Endpoint{r.endpoint}, nil
}

// Catalog 返回推荐模型清单。
func (r *VLLMRuntime) Catalog() []ModelRecommendation { return r.catalog }

// Health 返回健康状态。
func (r *VLLMRuntime) Health(ctx context.Context) ([]ModelHealth, error) {
	start := time.Now()
	h := ModelHealth{Endpoint: r.endpoint}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.endpoint.BaseURL+"/v1/models", nil)
	if err != nil {
		return nil, err
	}
	if r.endpoint.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+r.endpoint.APIKey)
	}
	resp, err := r.client.Do(req)
	if err != nil {
		h.Error = err.Error()
		return []ModelHealth{h}, nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		h.Error = "http error"
		return []ModelHealth{h}, nil
	}
	var out struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		h.Error = err.Error()
		return []ModelHealth{h}, nil
	}
	h.OK = true
	h.LatencyMs = time.Since(start).Milliseconds()
	for _, m := range out.Data {
		h.Models = append(h.Models, m.ID)
	}
	return []ModelHealth{h}, nil
}

// Pull vLLM 不支持在线拉取（由部署侧预置模型），返回提示错误。
func (r *VLLMRuntime) Pull(context.Context, string) error {
	return &ErrEndpointUnavailable{Purpose: PurposeChat}
}

// Route 按用途返回 vLLM 端点。
func (r *VLLMRuntime) Route(_ Purpose) (Endpoint, error) { return r.endpoint, nil }
