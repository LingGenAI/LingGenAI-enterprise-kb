// wizard.go — 模型向导（T-MODEL-02，REQ-17.2）：按内存推荐档位、自动登记、维度绑定校验。
package modelruntime

import (
	"fmt"
	"strings"
)

// Wizard 模型向导：依据推荐清单为设备选择模型并生成注册配置。
type Wizard struct {
	catalog []ModelRecommendation
}

// NewWizard 创建模型向导。
func NewWizard(catalog []ModelRecommendation) *Wizard {
	return &Wizard{catalog: catalog}
}

// RecommendForDevice 按设备内存（GB）为用途选择模型档位：
// 满足 min_ram_gb 的最高档；均不满足时返回 ErrEndpointUnavailable 并附降级建议。
func (w *Wizard) RecommendForDevice(ramGB int, p Purpose) (ModelRecommendation, error) {
	var best *ModelRecommendation
	for i, m := range w.catalog {
		if m.Purpose != p || m.MinRAMGB > ramGB {
			continue
		}
		if best == nil || m.MinRAMGB > best.MinRAMGB {
			mCopy := m
			best = &mCopy
			_ = i
		}
	}
	if best == nil {
		return ModelRecommendation{}, fmt.Errorf("%w（建议：降低并发/换小模型/切换企业平台端点）", &ErrEndpointUnavailable{Purpose: p})
	}
	return *best, nil
}

// ValidateEmbeddingDimension Embedding 维度绑定校验（REQ-19.4）：
// 模型维度与已有索引维度不一致时拒绝登记，必须走重建索引向导。
func ValidateEmbeddingDimension(modelDim, indexDim int) error {
	if indexDim == 0 {
		return nil // 尚无索引，任意维度可接受
	}
	if modelDim != indexDim {
		return fmt.Errorf("embedding 维度不兼容：模型 %d 维 vs 索引 %d 维，禁止混用；请先执行重建索引向导", modelDim, indexDim)
	}
	return nil
}

// GenerateBuiltinModelsYAML 生成上游 builtin_models.yaml 注册配置（Ollama source: local）。
// 复用上游声明式注册机制，无需手工编辑配置。
func GenerateBuiltinModelsYAML(recs []ModelRecommendation) string {
	var b strings.Builder
	b.WriteString("builtin_models:\n")
	for _, m := range recs {
		typ := map[Purpose]string{
			PurposeChat: "KnowledgeQA", PurposeEmbedding: "Embedding", PurposeRerank: "Rerank", PurposeAnalysis: "KnowledgeQA",
		}[m.Purpose]
		fmt.Fprintf(&b, "  - id: builtin-lgk-%s\n", m.Purpose)
		fmt.Fprintf(&b, "    type: %s\n", typ)
		b.WriteString("    source: local\n")
		fmt.Fprintf(&b, "    name: %s\n", m.Name)
		if m.Purpose == PurposeEmbedding && m.Dimension > 0 {
			b.WriteString("    parameters:\n      embedding_parameters:\n")
			fmt.Fprintf(&b, "        dimension: %d\n", m.Dimension)
		}
	}
	return b.String()
}
