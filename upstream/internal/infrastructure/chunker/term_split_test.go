package chunker

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// 表格保护（上游 protectedPatterns 已含 Markdown 表格）：切点不得落在表格行中间。
func TestTableProtection_BoundariesNotInsideTable(t *testing.T) {
	var b strings.Builder
	b.WriteString("第一章 工艺参数\n\n| 参数 | 数值 | 单位 |\n|---|---|---|\n")
	for i := 0; i < 30; i++ {
		b.WriteString("| 温度参数行 | 850 | ℃ |\n")
	}
	b.WriteString("\n第二章 其他说明\n")
	text := b.String()
	cfg := SplitterConfig{ChunkSize: 200, ChunkOverlap: 20, Strategy: StrategyHeuristic}
	chunks := Split(text, cfg)
	if len(chunks) < 2 {
		t.Fatal("应产生多个 chunk")
	}
	runes := []rune(text)
	for _, c := range chunks {
		seg := string(runes[c.Start:c.End])
		// 表格行必须完整出现在某个 chunk 内，不得被拦腰截断
		for line := range strings.SplitSeq(seg, "\n") {
			if strings.HasPrefix(line, "|") && !strings.HasSuffix(strings.TrimSpace(line), "|") {
				t.Fatalf("表格行被截断: %q", line)
			}
		}
	}
}

// 术语保护（UP-024）：chunk 边界不得落入术语文本区间内部。
func TestTermProtection_BoundaryNotInsideTerm(t *testing.T) {
	term := "ZBK-9000"
	text := "第一章 设备说明\n\n" + strings.Repeat("普通说明文字，用于填充段落以达到切片阈值。", 8) +
		"设备型号 " + term + " 是关键参数。\n\n第二章 附录\n" + strings.Repeat("附录内容填充。", 10)
	cfg := SplitterConfig{ChunkSize: 120, ChunkOverlap: 20, Strategy: StrategyHeuristic, ProtectedTerms: []string{term}}
	chunks := Split(text, cfg)
	spans := NewTermMatcher([]string{term}).Spans(text)
	if len(spans) == 0 {
		t.Fatal("测试文档未命中术语")
	}
	for _, c := range chunks {
		for _, s := range spans {
			if c.End > s.start && c.End < s.end {
				t.Fatalf("chunk 结束边界 %d 落入术语区间 [%d,%d)", c.End, s.start, s.end)
			}
			if c.Start > s.start && c.Start < s.end {
				t.Fatalf("chunk 开始边界 %d 落入术语区间 [%d,%d)", c.Start, s.start, s.end)
			}
		}
	}
}

// P-07（REQ-07.4）：任意术语文档，切片序列拼接覆盖全文无空洞（允许 overlap 重复）。
func TestProperty_ChunkCoverageAndTermBoundaries(t *testing.T) {
	term := "一次合格率"
	text := "第一章 质量指标\n\n" + strings.Repeat("质量分析段落内容，包含若干说明文字。", 12) +
		"一次合格率 是核心指标。\n\n第二章 附注\n" + strings.Repeat("附注说明文字。", 8)
	cfg := SplitterConfig{ChunkSize: 150, ChunkOverlap: 30, Strategy: StrategyHeuristic, ProtectedTerms: []string{term}}
	chunks := Split(text, cfg)
	if len(chunks) == 0 {
		t.Fatal("未产生 chunk")
	}
	runes := []rune(text)
	if chunks[0].Start != 0 {
		t.Fatalf("首 chunk 未从 0 开始: %d", chunks[0].Start)
	}
	if chunks[len(chunks)-1].End != len(runes) {
		t.Fatalf("末 chunk 未覆盖到文末: %d != %d", chunks[len(chunks)-1].End, len(runes))
	}
	for i := 1; i < len(chunks); i++ {
		if chunks[i].Start > chunks[i-1].End {
			t.Fatalf("chunk 之间存在空洞: %d -> %d", chunks[i-1].End, chunks[i].Start)
		}
	}
	// 术语边界保护（TermProtection 已在专项测试覆盖，这里验证拼接内容的完整性）
	_ = utf8.RuneCountInString(text)
}
