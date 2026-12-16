package modelruntime

import (
	"testing"
)

func TestCollectStatus_Advisories(t *testing.T) {
	rt := NewOllamaRuntime("http://127.0.0.1:1", []ModelRecommendation{
		{Name: "qwen2.5:32b", Purpose: PurposeChat, MinRAMGB: 32},
	})
	rep, err := CollectStatus(t.Context(), rt, 16)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Advisories) == 0 {
		t.Fatal("内存不足应产生降级建议")
	}
	if len(rep.Endpoints) != 1 || rep.Endpoints[0].OK {
		t.Fatalf("不可达端点应出现在状态报告中: %+v", rep.Endpoints)
	}
}
