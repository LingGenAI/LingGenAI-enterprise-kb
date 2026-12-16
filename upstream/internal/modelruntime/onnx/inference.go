// Package onnx LITE 内嵌 ONNX 推理（T-MODEL-07，REQ-19.1）。
// 目标：LITE 无算力盒子时，内嵌 ONNX Runtime 在 CPU 直接跑 Embedding/Rerank，
// 无需安装 Ollama 或任何外部模型服务（开箱即用的索引能力）。
// 分层：Tokenizer → OnnxSession（模型推理）→ 后处理（pooling/normalize/sigmoid）。
package onnx

import "math"

// Embedder 文本嵌入推理器（bge 系列 ONNX 模型）。
type Embedder interface {
	// Embed 返回每条文本的归一化向量（均值池化 + L2 归一化）。
	Embed(texts []string) ([][]float32, error)
}

// Reranker 重排推理器（bge-reranker 系列 ONNX 模型）。
type Reranker interface {
	// Score 返回 query-document 相关性得分（sigmoid 后）。
	Score(query, doc string) (float32, error)
}

// meanPool 对 token 级向量按 attention mask 做均值池化。
// hidden: [tokens][dim]，mask: [tokens]（1 有效 0 填充）。
func meanPool(hidden [][]float32, mask []float32) []float32 {
	if len(hidden) == 0 {
		return nil
	}
	dim := len(hidden[0])
	out := make([]float32, dim)
	var denom float32
	for i, vec := range hidden {
		m := float32(1.0)
		if i < len(mask) {
			m = mask[i]
		}
		if m == 0 {
			continue
		}
		denom += m
		for j := 0; j < dim; j++ {
			out[j] += vec[j] * m
		}
	}
	if denom > 0 {
		for j := 0; j < dim; j++ {
			out[j] /= denom
		}
	}
	return out
}

// l2Normalize L2 归一化（零向量原样返回）。
func l2Normalize(vec []float32) []float32 {
	var sum float64
	for _, v := range vec {
		sum += float64(v) * float64(v)
	}
	if sum == 0 {
		return vec
	}
	inv := float32(1.0 / math.Sqrt(sum))
	out := make([]float32, len(vec))
	for i, v := range vec {
		out[i] = v * inv
	}
	return out
}

// sigmoid  logistic 函数（rerank 得分映射）。
func sigmoid(x float32) float32 {
	return float32(1.0 / (1.0 + math.Exp(-float64(x))))
}
