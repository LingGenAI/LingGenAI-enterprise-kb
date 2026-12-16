package modelruntime

import (
	"strings"
	"testing"
)

func TestRecommendForDevice(t *testing.T) {
	catalog := []ModelRecommendation{
		{Name: "qwen2.5:32b", Purpose: PurposeChat, MinRAMGB: 32},
		{Name: "qwen2.5:14b", Purpose: PurposeChat, MinRAMGB: 16},
		{Name: "qwen2.5:7b", Purpose: PurposeChat, MinRAMGB: 8},
	}
	w := NewWizard(catalog)
	// 128GB 选 32B 档
	rec, err := w.RecommendForDevice(128, PurposeChat)
	if err != nil || rec.Name != "qwen2.5:32b" {
		t.Fatalf("大内存应推荐 32B: %v %v", rec, err)
	}
	// 16GB 选 14B 档
	rec, err = w.RecommendForDevice(16, PurposeChat)
	if err != nil || rec.Name != "qwen2.5:14b" {
		t.Fatalf("16GB 应推荐 14B: %v %v", rec, err)
	}
	// 4GB 无可用档位
	if _, err := w.RecommendForDevice(4, PurposeChat); err == nil {
		t.Fatal("内存不足应返回降级建议错误")
	}
}

func TestValidateEmbeddingDimension(t *testing.T) {
	if err := ValidateEmbeddingDimension(1024, 0); err != nil {
		t.Fatalf("无索引应接受: %v", err)
	}
	if err := ValidateEmbeddingDimension(1024, 1024); err != nil {
		t.Fatalf("维度一致应接受: %v", err)
	}
	if err := ValidateEmbeddingDimension(768, 1024); err == nil {
		t.Fatal("维度不一致应拒绝并提示重建索引")
	}
}

func TestGenerateBuiltinModelsYAML(t *testing.T) {
	out := GenerateBuiltinModelsYAML([]ModelRecommendation{
		{Name: "qwen2.5:14b", Purpose: PurposeChat},
		{Name: "bge-m3", Purpose: PurposeEmbedding, Dimension: 1024},
	})
	for _, want := range []string{"builtin-lgk-chat", "builtin-lgk-embedding", "qwen2.5:14b", "bge-m3", "dimension: 1024"} {
		if !strings.Contains(out, want) {
			t.Fatalf("生成的 YAML 缺少 %q:\n%s", want, out)
		}
	}
}
