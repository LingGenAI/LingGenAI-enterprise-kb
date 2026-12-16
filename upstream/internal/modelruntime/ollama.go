// ollama.go — Ollama 运行时实现（T-MODEL-01）。
package modelruntime

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// OllamaRuntime Ollama 运行时（默认 http://127.0.0.1:11434）。
type OllamaRuntime struct {
	endpoint Endpoint
	client   *http.Client
	catalog  []ModelRecommendation
}

// NewOllamaRuntime 创建 Ollama 运行时（baseURL 为空用默认回环地址）。
func NewOllamaRuntime(baseURL string, catalog []ModelRecommendation) *OllamaRuntime {
	if baseURL == "" {
		baseURL = "http://127.0.0.1:11434"
	}
	return &OllamaRuntime{
		endpoint: Endpoint{Kind: "ollama", BaseURL: baseURL},
		client:   &http.Client{Timeout: 30 * time.Second},
		catalog:  catalog,
	}
}

// Discover 探测 Ollama 端点（/api/tags 可达即认为存在）。
func (r *OllamaRuntime) Discover(ctx context.Context) ([]Endpoint, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.endpoint.BaseURL+"/api/tags", nil)
	if err != nil {
		return nil, err
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, nil // 不可达视为未发现，不报错
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, nil
	}
	return []Endpoint{r.endpoint}, nil
}

// Catalog 返回推荐模型清单。
func (r *OllamaRuntime) Catalog() []ModelRecommendation { return r.catalog }

type ollamaTagsResponse struct {
	Models []struct {
		Name string `json:"name"`
	} `json:"models"`
}

// Health 返回健康状态（/api/tags 模型列表与延迟）。
func (r *OllamaRuntime) Health(ctx context.Context) ([]ModelHealth, error) {
	start := time.Now()
	h := ModelHealth{Endpoint: r.endpoint}
	ctx, cancel := context.WithTimeout(ctx, healthTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.endpoint.BaseURL+"/api/tags", nil)
	if err != nil {
		return nil, err
	}
	resp, err := r.client.Do(req)
	if err != nil {
		h.Error = err.Error()
		h.LatencyMs = time.Since(start).Milliseconds()
		return []ModelHealth{h}, nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		h.Error = fmt.Sprintf("http %d", resp.StatusCode)
		return []ModelHealth{h}, nil
	}
	var tags ollamaTagsResponse
	if err := json.NewDecoder(resp.Body).Decode(&tags); err != nil {
		h.Error = err.Error()
		return []ModelHealth{h}, nil
	}
	h.OK = true
	h.LatencyMs = time.Since(start).Milliseconds()
	for _, m := range tags.Models {
		h.Models = append(h.Models, m.Name)
	}
	return []ModelHealth{h}, nil
}

// Pull 一键拉取模型（Ollama /api/pull，阻塞至完成）。
func (r *OllamaRuntime) Pull(ctx context.Context, model string) error {
	body, _ := json.Marshal(map[string]any{"name": model, "stream": false})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.endpoint.BaseURL+"/api/pull", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := r.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("ollama pull http %d: %s", resp.StatusCode, raw)
	}
	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return err
	}
	if status, _ := result["status"].(string); status != "success" {
		return fmt.Errorf("ollama pull failed: %v", result)
	}
	return nil
}

// Route 按用途返回 Ollama 端点（模型名由调用方从 Catalog 选择）。
func (r *OllamaRuntime) Route(_ Purpose) (Endpoint, error) {
	return r.endpoint, nil
}

// RecommendedModel 按用途返回推荐模型名（取清单首个匹配项）。
func (r *OllamaRuntime) RecommendedModel(p Purpose) (string, error) {
	for _, m := range r.catalog {
		if m.Purpose == p {
			return m.Name, nil
		}
	}
	return "", &ErrEndpointUnavailable{Purpose: p}
}
