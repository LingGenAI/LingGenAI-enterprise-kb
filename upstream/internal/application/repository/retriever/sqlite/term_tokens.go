// term_tokens.go — 术语归一化整词 token（T-RET-01/04，REQ-08.3）。
// 问题：含连字符/空格/点的型号（如 ZBK-9000）会被 bigram/unicode61 切碎，
// 导致型号精确匹配失效。方案：索引与查询统一追加"归一化术语 token"
// （去分隔符、小写），使 ZBK-9000 / ZBK 9000 / zbk9000 归一为同一 token。
package sqlite

import (
	"strings"
	"unicode"
)

// normalizeTermToken 术语归一化：小写 + 去除全部空白/标点/符号（保留字母数字与汉字）。
func normalizeTermToken(term string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(term)) {
		if unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsSymbol(r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// termTokens 返回文本中命中术语的归一化 token。
// 归一化作用于匹配阶段：全文与术语统一去分隔符后判定包含，
// 使 ZBK-9000 / ZBK 9000 / zbk9000 三种写法视为同一型号（OR 扩展召回，不减少原召回）。
func termTokens(text string, terms []string) []string {
	if len(terms) == 0 || text == "" {
		return nil
	}
	normalizedText := normalizeTermToken(text)
	seen := map[string]bool{}
	var out []string
	for _, term := range terms {
		nt := normalizeTermToken(term)
		if nt == "" || seen[nt] {
			continue
		}
		if strings.Contains(normalizedText, nt) {
			out = append(out, nt)
			seen[nt] = true
		}
	}
	return out
}

// tokenizeWithTerms 在 bigram 分词基础上追加术语归一化 token（索引与查询共用）。
func tokenizeWithTerms(text string, terms []string) string {
	base := tokenizeCJKBigram(text)
	toks := termTokens(text, terms)
	if len(toks) == 0 {
		return base
	}
	return base + " " + strings.Join(toks, " ")
}

// sanitizeFTS5QueryWithTerms 在 sanitizeFTS5Query 基础上追加术语归一化 token（OR 连接）。
func sanitizeFTS5QueryWithTerms(q string, terms []string) string {
	base := sanitizeFTS5Query(q)
	toks := termTokens(q, terms)
	if len(toks) == 0 {
		return base
	}
	var extra []string
	for _, tok := range toks {
		extra = append(extra, `"`+strings.ReplaceAll(tok, `"`, `""`)+`"`)
	}
	if base == "" {
		return strings.Join(extra, " OR ")
	}
	return base + " OR " + strings.Join(extra, " OR ")
}
