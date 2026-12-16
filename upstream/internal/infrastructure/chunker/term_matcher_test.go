package chunker

import (
	"testing"
)

func TestTermMatcher_Spans(t *testing.T) {
	m := NewTermMatcher([]string{"ZBK-9000", "一次合格率", "ZBK", ""})
	text := "设备 ZBK-9000 的一次合格率指标"
	spans := m.Spans(text)
	if len(spans) == 0 {
		t.Fatal("应命中术语")
	}
	// 合并后最长区间应覆盖 "ZBK-9000"（rune 区间 3~11）
	found := false
	for _, s := range spans {
		if s.start == 3 && s.end == 11 {
			found = true
		}
	}
	if !found {
		t.Fatalf("未命中 ZBK-9000 区间: %+v", spans)
	}
}

func TestTermMatcher_NoMatch(t *testing.T) {
	m := NewTermMatcher([]string{"不存在的术语"})
	if spans := m.Spans("完全无关的文本"); len(spans) != 0 {
		t.Fatalf("不应命中: %+v", spans)
	}
}
