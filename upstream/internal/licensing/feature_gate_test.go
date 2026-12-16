package licensing

import "testing"

// P-21（REQ-21.3）：LITE 授权下任意 ENT 功能调用路径均被拒绝。
func TestFeatureGate_LiteBlocksENTFeatures(t *testing.T) {
	g := NewFeatureGate(EditionLite, nil)
	for _, f := range []Feature{FeatureMultiSpace, FeatureVLM, FeatureAVParse, FeatureKnowledgeGraph, FeatureDoris} {
		if g.Allowed(f) {
			t.Errorf("LITE 下 %s 应被拒绝", f)
		}
	}
	if !g.Allowed(FeatureAnalytics) {
		t.Error("LITE 的经营分析基础能力应开放")
	}
}

func TestFeatureGate_ENTAllowsAll(t *testing.T) {
	g := NewFeatureGate(EditionENT, nil)
	for _, f := range []Feature{FeatureMultiSpace, FeatureVLM, FeatureAVParse, FeatureKnowledgeGraph, FeatureDoris, FeatureAnalytics} {
		if !g.Allowed(f) {
			t.Errorf("ENT 下 %s 应允许", f)
		}
	}
}

func TestFeatureGate_TrialUsesLiteRules(t *testing.T) {
	g := NewFeatureGate(EditionTrial, nil)
	if g.Allowed(FeatureVLM) {
		t.Error("试用版按 LITE 门控，VLM 应拒绝")
	}
}
