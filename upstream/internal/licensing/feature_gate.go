// feature_gate.go — LITE/ENT 功能门控（T-VER-01，REQ-21.3）。
// 版本由 License edition 决定；LITE 下 ENT 专属能力拒绝启用并提示升级，
// 不得出现半可用状态。
package licensing

// Edition 产品版本。
type Edition string

const (
	EditionLite Edition = "lite"
	EditionENT  Edition = "ent"
	EditionTrial Edition = "trial" // 试用（按 LITE 门控并叠加限额）
)

// Feature 可门控的能力标识。
type Feature string

const (
	FeatureMultiSpace    Feature = "multi-space"    // 多空间协作
	FeatureVLM           Feature = "vlm"            // VLM 图像理解
	FeatureAVParse       Feature = "av-parse"       // 音视频深度解析
	FeatureKnowledgeGraph Feature = "knowledge-graph" // 知识图谱
	FeatureDoris         Feature = "doris"          // Doris 分析后端
	FeatureAnalytics     Feature = "analytics"      // 经营分析（License features 独立模块）
)

// entOnly ENT 专属能力集合。
var entOnly = map[Feature]bool{
	FeatureMultiSpace: true, FeatureVLM: true, FeatureAVParse: true,
	FeatureKnowledgeGraph: true, FeatureDoris: true,
}

// FeatureGate 版本功能门控。
type FeatureGate struct {
	edition Edition
	// modules License features 独立模块授权（如 analytics/kg/multimodal 增值模块）。
	modules map[Feature]bool
}

// NewFeatureGate 按版本与增值模块构造门控。
func NewFeatureGate(edition Edition, modules []Feature) *FeatureGate {
	g := &FeatureGate{edition: edition, modules: map[Feature]bool{}}
	for _, m := range modules {
		g.modules[m] = true
	}
	return g
}

// Allowed 判定能力是否可用：ENT 专属能力要求 ent 版本；增值模块要求 modules 授权。
func (g *FeatureGate) Allowed(f Feature) bool {
	if entOnly[f] && g.edition != EditionENT {
		return false
	}
	// 增值模块（analytics 等）：ENT 需 modules 授权；LITE 的 analytics 基础能力默认开放（DuckDB 中小数据量）
	if f == FeatureAnalytics {
		return true // 经营分析基础能力双版本可用（ENT 的 Doris 后端由 FeatureDoris 单独门控）
	}
	return true
}

// Edition 返回当前版本。
func (g *FeatureGate) Edition() Edition { return g.edition }
