// catalog.go — 推荐清单加载（T-MODEL-02）。
package modelruntime

import (
	"os"

	"gopkg.in/yaml.v3"
)

// LoadCatalog 从 lgk_models.local.yaml 加载推荐清单。
func LoadCatalog(path string) ([]ModelRecommendation, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Catalog []ModelRecommendation `yaml:"catalog"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	return doc.Catalog, nil
}
