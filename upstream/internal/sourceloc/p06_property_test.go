package sourceloc

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Tencent/WeKnora/internal/types"
	"pgregory.net/rapid"
)

// P-06（REQ-09.2）：任意文档分块与引用区间，SourceLocators 必须满足：
// ① 每个返回引用可映射回原文页码（page>0 或文本偏移区间有效）；
// ② 引用 Quote 是原文的真实子串（内容一致，不编造）；
// ③ 区间 locators 覆盖该区间触及的全部页码。
func TestProperty_SourceLocators_PageAndQuoteConsistency(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		// 构造 3~8 个段落，每段属于不同页码的 SourceBlock。
		n := rapid.IntRange(3, 8).Draw(rt, "blocks")
		var markdown strings.Builder
		var blocks []types.SourceBlock
		offset := 0
		for i := 0; i < n; i++ {
			text := rapid.StringMatching(`[a-z0-9 ]{10,60}`).Draw(rt, "text")
			page := i + 1
			blockText := "段落" + string(rune('A'+i)) + "：" + text + "\n"
			runeLen := utf8.RuneCountInString(blockText)
			blocks = append(blocks, types.SourceBlock{
				Start: offset, End: offset + runeLen,
				Locator: types.SourceLocator{Type: types.SourceLocatorPDF, Page: page},
			})
			markdown.WriteString(blockText)
			offset += runeLen
		}
		full := markdown.String()
		total := utf8.RuneCountInString(full)

		start := rapid.IntRange(0, total-2).Draw(rt, "start")
		end := rapid.IntRange(start+1, total).Draw(rt, "end")

		idx := NewIndex(full, blocks)
		locs := idx.Locators(start, end)
		if len(locs) == 0 {
			rt.Fatalf("区间 [%d,%d) 未返回任何 locator", start, end)
		}

		// ①② 每个引用页码有效且 Quote 为原文子串（上游 Quote 有空白折叠的展示规范化，
		// 故按 strings.Fields 归一化后比较）。
		normalize := func(s string) string { return strings.Join(strings.Fields(s), " ") }
		normalizedFull := normalize(full)
		for _, loc := range locs {
			if loc.Page <= 0 && loc.End <= loc.Start {
				rt.Fatalf("locator 无有效页码或偏移: %+v", loc)
			}
			if loc.Quote != "" && !strings.Contains(normalizedFull, normalize(loc.Quote)) {
				rt.Fatalf("Quote 归一化后不是原文子串（页码 %d）: %q", loc.Page, loc.Quote)
			}
		}

		// ③ 区间触及的页码必须全部出现在 locators 中
		coveredPages := map[int]bool{}
		for _, loc := range locs {
			if loc.Page > 0 {
				coveredPages[loc.Page] = true
			}
		}
		for _, b := range blocks {
			if b.End > start && b.Start < end { // 有重叠
				if !coveredPages[b.Locator.Page] {
					rt.Fatalf("区间 [%d,%d) 触及页码 %d 但 locators 未覆盖", start, end, b.Locator.Page)
				}
			}
		}
	})
}
