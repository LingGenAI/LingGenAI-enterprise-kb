package sqlite

import (
	"strings"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"pgregory.net/rapid"
)

// P-03（REQ-11.2，检索层权限前置过滤）：任意非空知识库 ID 集合，
// 过滤 WHERE 必须包含 knowledge_base_id 限制且仅含这些 ID（越权旁路不得存在）。
func TestProperty_FilterWhereAlwaysScopesKB(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		n := rapid.IntRange(1, 4).Draw(rt, "kb-count")
		ids := make([]string, n)
		for i := range ids {
			ids[i] = rapid.StringMatching(`kb-[a-z0-9]{4,10}`).Draw(rt, "kb")
		}
		parts := buildFilterWhere(types.RetrieveParams{KnowledgeBaseIDs: ids}, "e")
		if len(parts) == 0 {
			rt.Fatal("非空 KnowledgeBaseIDs 未生成任何过滤条件")
		}
		var clause string
		for _, p := range parts {
			if strings.Contains(p.clause, "knowledge_base_id IN") {
				clause = p.clause
			}
		}
		if clause == "" {
			rt.Fatal("缺少 knowledge_base_id 过滤条件")
		}
		// 过滤参数必须全部属于授权 ID 集合
		for _, p := range parts {
			for _, a := range p.args {
				s, ok := a.(string)
				if !ok {
					continue
				}
				if !contains(ids, s) {
					rt.Fatalf("过滤参数包含未授权 ID: %s（授权集合 %v）", s, ids)
				}
			}
		}
	})
}

func contains(ids []string, v string) bool {
	for _, id := range ids {
		if id == v {
			return true
		}
	}
	return false
}

// 走查记录：空 KnowledgeBaseIDs 时 repository 不过滤（由上层鉴权决定 kb 列表），
// 该行为必须在服务层强制约束（见 design 风险备注）。
func TestFilterWhere_EmptyKBIDsBehavior(t *testing.T) {
	parts := buildFilterWhere(types.RetrieveParams{}, "e")
	for _, p := range parts {
		if strings.Contains(p.clause, "knowledge_base_id") {
			t.Fatal("空 IDs 不应生成 kb 过滤（由上层鉴权约束）")
		}
	}
}
