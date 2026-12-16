// manifest.go — 模型资产清单（T-MODEL-06，REQ-19.2）。
package assets

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Asset 模型资产条目（lgk_assets.yaml）。
type Asset struct {
	Name      string   `yaml:"name"`
	Purpose   string   `yaml:"purpose"` // embedding | rerank | chat | ocr | asr | vlm
	FileName  string   `yaml:"filename"`
	SHA256    string   `yaml:"sha256"`
	Size      int64    `yaml:"size"`
	SourceURLs []string `yaml:"source_urls"` // 有序：私有 Release / ModelScope 镜像
	MinRAMGB  int      `yaml:"min_ram_gb"`
}

// Manifest 资产清单。
type Manifest struct {
	Assets []Asset `yaml:"assets"`
}

// LoadManifest 从路径加载资产清单。
func LoadManifest(path string) (*Manifest, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := yaml.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// Get 按名称取资产。
func (m *Manifest) Get(name string) (Asset, bool) {
	for _, a := range m.Assets {
		if a.Name == name {
			return a, true
		}
	}
	return Asset{}, false
}
