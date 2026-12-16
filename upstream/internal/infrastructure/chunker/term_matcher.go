// term_matcher.go — 术语匹配器（T-PARSE-02/03，REQ-07.4）。
// 自研 Aho-Corasick 多模式匹配，用于切片边界术语保护（切点不落入术语区间）
// 与后续查询侧术语扩展。中文按 rune 处理，大小写不敏感（英文术语）。
package chunker

import (
	"sort"
	"strings"
)

// termNode Aho-Corasick 自动机节点。
type termNode struct {
	children map[rune]*termNode
	fail     *termNode
	// outputs 到达该节点时命中的术语（含 fail 链合并）。
	outputs []string
}

// TermMatcher 多术语匹配器。
type TermMatcher struct {
	root *termNode
}

// NewTermMatcher 以术语集构建匹配器（自动忽略空串与重复项）。
func NewTermMatcher(terms []string) *TermMatcher {
	m := &TermMatcher{root: &termNode{children: map[rune]*termNode{}}}
	for _, term := range terms {
		t := strings.TrimSpace(term)
		if t == "" {
			continue
		}
		node := m.root
		for _, r := range []rune(t) {
			if node.children[r] == nil {
				node.children[r] = &termNode{children: map[rune]*termNode{}}
			}
			node = node.children[r]
		}
		node.outputs = append(node.outputs, t)
	}
	// 构建 fail 链并合并 outputs（BFS）
	queue := []*termNode{m.root}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		for r, child := range node.children {
			fail := node.fail
			for fail != nil && fail.children[r] == nil {
				fail = fail.fail
			}
			if fail == nil {
				child.fail = m.root
			} else {
				child.fail = fail.children[r]
			}
			if child.fail != nil {
				child.outputs = append(child.outputs, child.fail.outputs...)
			}
			queue = append(queue, child)
		}
	}
	return m
}

// Spans 返回文本中所有术语命中的 rune 区间（已按 start 排序并合并重叠）。
func (m *TermMatcher) Spans(text string) []span {	if m == nil || m.root == nil || len(text) == 0 {
		return nil
	}
	var matches []span
	node := m.root
	for i, r := range []rune(text) {
		for node != m.root && node.children[r] == nil {
			node = node.fail
		}
		if child, ok := node.children[r]; ok {
			node = child
		} else {
			node = m.root
			if child, ok := m.root.children[r]; ok {
				node = child
			}
		}
		for _, term := range node.outputs {
			matches = append(matches, span{start: i - len([]rune(term)) + 1, end: i + 1})
		}
	}
	if len(matches) == 0 {
		return nil
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].start != matches[j].start {
			return matches[i].start < matches[j].start
		}
		return matches[i].end > matches[j].end
	})
	// 合并重叠区间
	out := matches[:0]
	lastEnd := -1
	for _, s := range matches {
		if s.start >= lastEnd {
			out = append(out, s)
			lastEnd = s.end
		} else if s.end > lastEnd {
			out[len(out)-1].end = s.end
			lastEnd = s.end
		}
	}
	return out
}

// MatchRanges 以导出形式返回命中区间 [start,end)（rune 偏移），供包外消费者使用。
func (m *TermMatcher) MatchRanges(text string) [][2]int {
	spans := m.Spans(text)
	out := make([][2]int, 0, len(spans))
	for _, s := range spans {
		out = append(out, [2]int{s.start, s.end})
	}
	return out
}
