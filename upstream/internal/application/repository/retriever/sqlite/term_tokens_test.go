package sqlite

import (
	"strings"
	"testing"
)

func TestNormalizeTermToken(t *testing.T) {
	cases := map[string]string{
		"ZBK-9000":    "zbk9000",
		"ZBK 9000":    "zbk9000",
		"zbk_9000":    "zbk9000",
		" 一次合格率 ": "一次合格率",
		"FPY-2024":    "fpy2024",
	}
	for in, want := range cases {
		if got := normalizeTermToken(in); got != want {
			t.Errorf("normalizeTermToken(%q) = %q，期望 %q", in, got, want)
		}
	}
}

func TestTokenizeWithTerms_AppendsNormalizedTokens(t *testing.T) {
	text := "设备型号 ZBK-9000 的一次合格率"
	got := tokenizeWithTerms(text, []string{"ZBK-9000", "一次合格率"})
	if !strings.Contains(got, "zbk9000") {
		t.Fatalf("应包含归一化型号 token zbk9000: %q", got)
	}
	if !strings.Contains(got, "一次合格率") {
		t.Fatalf("应包含术语 token 一次合格率: %q", got)
	}
}

func TestSanitizeFTS5QueryWithTerms_ORJoin(t *testing.T) {
	q := sanitizeFTS5QueryWithTerms("ZBK 9000 合格率", []string{"ZBK-9000"})
	if !strings.Contains(q, `"zbk9000"`) {
		t.Fatalf("查询应包含归一化型号 token: %q", q)
	}
	if !strings.Contains(q, "OR") {
		t.Fatalf("多 token 应以 OR 连接: %q", q)
	}
}

// 端到端：归一化使三种型号写法互相命中（FTS5 索引与查询同一分词逻辑）。
func TestFTS5_ModelNumberNormalizedMatch(t *testing.T) {
	terms := []string{"ZBK-9000"}
	doc1 := tokenizeWithTerms("设备 ZBK-9000 参数", terms)
	doc2 := tokenizeWithTerms("设备 ZBK 9000 参数", terms)
	doc3 := tokenizeWithTerms("设备 zbk9000 参数", terms)
	query := sanitizeFTS5QueryWithTerms("ZBK-9000", terms)
	// 三种写法归一后都应包含相同 token，且查询也包含该 token
	for _, doc := range []string{doc1, doc2, doc3} {
		if !strings.Contains(doc, "zbk9000") {
			t.Fatalf("文档未包含归一化 token: %q", doc)
		}
	}
	if !strings.Contains(query, `"zbk9000"`) {
		t.Fatalf("查询未包含归一化 token: %q", query)
	}
}
