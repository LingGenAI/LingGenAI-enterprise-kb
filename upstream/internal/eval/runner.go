// Package eval 检索与问答评测 runner（T-RET-03，REQ-08.5/16）。
// 指标：Recall@K（命中期望来源的查询比例）、引用正确率（返回结果中命中期望来源比例）、
// P95 延迟。支持混合检索开关 A/B 对比（两个检索函数同集对比），JSON 导出。
package eval

import (
	"context"
	"sort"
	"time"
)

// Case 一条评测用例（对应 eval/dataset/*.jsonl 的 question/expected_sources）。
type Case struct {
	ID              string   `json:"id"`
	Type            string   `json:"type"`
	Question        string   `json:"question"`
	ExpectedSources []string `json:"expected_sources"`
}

// Result 检索返回的一条结果（知识文档/块标识与溯源信息）。
type Result struct {
	KnowledgeID string  `json:"knowledge_id"`
	ChunkID     string  `json:"chunk_id"`
	Source      string  `json:"source"` // 与 expected_sources 同口径的来源标识
	Score       float64 `json:"score"`
}

// RetrievalFunc 检索函数（混合检索开/关两种实现注入）。
type RetrievalFunc func(ctx context.Context, kbID, query string) ([]Result, error)

// Report 单模式评测报告。
type Report struct {
	Mode            string  `json:"mode"`
	Total           int     `json:"total"`
	RecallAtK       float64 `json:"recall_at_k"`
	CitationCorrect float64 `json:"citation_correct"`
	P50Ms           int64   `json:"p50_ms"`
	P95Ms           int64   `json:"p95_ms"`
	// Failures 未命中期望来源的用例 ID（用于难例分析）。
	Failures []string `json:"failures"`
}

// ABReport 混合检索 A/B 对比报告。
type ABReport struct {
	K       int      `json:"k"`
	A       Report   `json:"a"`
	B       Report   `json:"b"`
	Delta   float64  `json:"delta_recall"` // A-B Recall@K 差值
	CaseIDs []string `json:"case_ids"`
}

// Run 执行单模式评测。
func Run(ctx context.Context, mode string, kbID string, cases []Case, k int, fn RetrievalFunc) (Report, error) {
	rep := Report{Mode: mode, Total: len(cases)}
	if k <= 0 {
		k = 5
	}
	var hitQueries, totalCitations, correctCitations int
	latencies := make([]int64, 0, len(cases))
	for _, c := range cases {
		start := time.Now()
		results, err := fn(ctx, kbID, c.Question)
		latencies = append(latencies, time.Since(start).Milliseconds())
		if err != nil {
			rep.Failures = append(rep.Failures, c.ID)
			continue
		}
		if k < len(results) {
			results = results[:k]
		}
		expected := map[string]bool{}
		for _, s := range c.ExpectedSources {
			expected[s] = true
		}
		hit := false
		for _, r := range results {
			totalCitations++
			if expected[r.Source] || expected[r.KnowledgeID] {
				correctCitations++
				hit = true
			}
		}
		if hit {
			hitQueries++
		} else {
			rep.Failures = append(rep.Failures, c.ID)
		}
	}
	if len(cases) > 0 {
		rep.RecallAtK = float64(hitQueries) / float64(len(cases))
	}
	if totalCitations > 0 {
		rep.CitationCorrect = float64(correctCitations) / float64(totalCitations)
	}
	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	rep.P50Ms = percentile(latencies, 0.50)
	rep.P95Ms = percentile(latencies, 0.95)
	return rep, nil
}

// RunAB 同集 A/B 对比评测（A=混合检索开，B=仅向量或仅关键词）。
func RunAB(ctx context.Context, kbID string, cases []Case, k int, fnA, fnB RetrievalFunc) (ABReport, error) {
	a, err := Run(ctx, "hybrid", kbID, cases, k, fnA)
	if err != nil {
		return ABReport{}, err
	}
	b, err := Run(ctx, "baseline", kbID, cases, k, fnB)
	if err != nil {
		return ABReport{}, err
	}
	ids := make([]string, 0, len(cases))
	for _, c := range cases {
		ids = append(ids, c.ID)
	}
	return ABReport{K: k, A: a, B: b, Delta: a.RecallAtK - b.RecallAtK, CaseIDs: ids}, nil
}

func percentile(sorted []int64, p float64) int64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(float64(len(sorted)-1) * p)
	return sorted[idx]
}
