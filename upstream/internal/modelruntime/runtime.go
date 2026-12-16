// Package modelruntime 本地模型运行时管理（T-MODEL-01，REQ-17）。
// 统一抽象：Ollama / vLLM（OpenAI 兼容）端点探测、模型清单、健康检查、按用途路由。
package modelruntime

import (
	"context"
	"time"
)

// Purpose 模型用途（按用途分别路由端点）。
type Purpose string

const (
	PurposeChat      Purpose = "chat"
	PurposeEmbedding Purpose = "embedding"
	PurposeRerank    Purpose = "rerank"
	PurposeAnalysis  Purpose = "analysis"
)

// Endpoint 模型端点。
type Endpoint struct {
	Kind    string `json:"kind"` // ollama | vllm | openai-compatible
	BaseURL string `json:"base_url"`
	APIKey  string `json:"-"`
}

// ModelRecommendation 推荐模型（用于模型向导与一键拉取）。
type ModelRecommendation struct {
	Name       string  `json:"name"`        // Ollama 模型名（如 qwen2.5:14b）
	Purpose    Purpose `json:"purpose"`
	Dimension  int     `json:"dimension"`   // Embedding 维度（嵌入模型必填）
	MinRAMGB   int     `json:"min_ram_gb"`  // 最低统一内存/显存要求（GB）
	SizeHintGB float64 `json:"size_hint_gb"`
}

// ModelHealth 模型端点健康状态。
type ModelHealth struct {
	Endpoint Endpoint `json:"endpoint"`
	OK       bool     `json:"ok"`
	LatencyMs int64   `json:"latency_ms"`
	Models   []string `json:"models"`
	Error    string   `json:"error,omitempty"`
}

// Runtime 模型运行时接口。
type Runtime interface {
	// Discover 探测本机/局域网可用端点。
	Discover(ctx context.Context) ([]Endpoint, error)
	// Catalog 返回推荐模型清单（按用途）。
	Catalog() []ModelRecommendation
	// Pull 一键拉取模型（Ollama）。
	Pull(ctx context.Context, model string) error
	// Health 返回端点健康状态（含模型列表与延迟）。
	Health(ctx context.Context) ([]ModelHealth, error)
	// Route 按用途返回应使用的端点（默认本地，可覆盖企业平台）。
	Route(purpose Purpose) (Endpoint, error)
}

// ErrEndpointUnavailable 端点不可用错误。
type ErrEndpointUnavailable struct{ Purpose Purpose }

func (e *ErrEndpointUnavailable) Error() string {
	return "no available model endpoint for purpose: " + string(e.Purpose)
}

// healthTimeout 健康检查默认超时。
const healthTimeout = 5 * time.Second
