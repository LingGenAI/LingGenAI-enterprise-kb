package container

import (
	"os"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// T-PLAT-01：enterprise-platform 预置模型模板必须含对话/嵌入/重排三条目，
// 且均为 OpenAI 兼容 generic provider、变量引用格式合法（${LGK_*}）。
func TestLgkModelsTemplate(t *testing.T) {
	raw, err := os.ReadFile("../../config/lgk_models.yaml")
	if err != nil {
		t.Fatalf("读取 lgk_models.yaml 失败: %v", err)
	}
	var doc struct {
		BuiltinModels []struct {
			ID         string `yaml:"id"`
			Type       string `yaml:"type"`
			Source     string `yaml:"source"`
			Parameters struct {
				BaseURL  string `yaml:"base_url"`
				APIKey   string `yaml:"api_key"`
				Provider string `yaml:"provider"`
			} `yaml:"parameters"`
		} `yaml:"builtin_models"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("lgk_models.yaml 解析失败: %v", err)
	}
	wantTypes := map[string]bool{"KnowledgeQA": false, "Embedding": false, "Rerank": false}
	if len(doc.BuiltinModels) != 3 {
		t.Fatalf("应含 3 个模型条目，实际 %d", len(doc.BuiltinModels))
	}
	for _, m := range doc.BuiltinModels {
		if _, ok := wantTypes[m.Type]; !ok {
			t.Errorf("未知模型类型 %q", m.Type)
			continue
		}
		wantTypes[m.Type] = true
		if m.Parameters.Provider != "generic" {
			t.Errorf("%s provider 应为 generic（OpenAI 兼容），实际 %q", m.ID, m.Parameters.Provider)
		}
		for _, v := range []string{m.Parameters.BaseURL, m.Parameters.APIKey} {
			if !strings.HasPrefix(v, "${LGK_") || !strings.HasSuffix(v, "}") {
				t.Errorf("%s 变量引用格式非法: %q", m.ID, v)
			}
		}
	}
	for typ, ok := range wantTypes {
		if !ok {
			t.Errorf("缺少模型类型 %s", typ)
		}
	}
}
