package eval

import (
	"context"
	"testing"
)

func fakeResults(results map[string][]Result) RetrievalFunc {
	return func(_ context.Context, _, query string) ([]Result, error) {
		return results[query], nil
	}
}

func TestRun_Metrics(t *testing.T) {
	cases := []Case{
		{ID: "q1", Question: "额定压力", ExpectedSources: []string{"doc-a.pdf"}},
		{ID: "q2", Question: "一次合格率", ExpectedSources: []string{"doc-b.pdf"}},
		{ID: "q3", Question: "未知内容", ExpectedSources: []string{"doc-c.pdf"}},
	}
	fn := fakeResults(map[string][]Result{
		"额定压力":   {{KnowledgeID: "k1", Source: "doc-a.pdf", Score: 0.9}},
		"一次合格率": {{KnowledgeID: "k2", Source: "doc-b.pdf", Score: 0.8}, {KnowledgeID: "k3", Source: "other.pdf", Score: 0.7}},
		"未知内容":   {{KnowledgeID: "k4", Source: "other.pdf", Score: 0.6}},
	})
	rep, err := Run(context.Background(), "hybrid", "kb1", cases, 5, fn)
	if err != nil {
		t.Fatal(err)
	}
	// 2/3 命中（q1/q2），引用正确率 2/4（4 条引用中 2 条命中）
	if rep.RecallAtK < 0.66 || rep.RecallAtK > 0.67 {
		t.Fatalf("Recall@K 错误: %v", rep.RecallAtK)
	}
	if rep.CitationCorrect != 0.5 {
		t.Fatalf("引用正确率错误: %v", rep.CitationCorrect)
	}
	if len(rep.Failures) != 1 || rep.Failures[0] != "q3" {
		t.Fatalf("失败用例应仅 q3: %v", rep.Failures)
	}
}

func TestRunAB_Delta(t *testing.T) {
	cases := []Case{{ID: "q1", Question: "ZBK-9000", ExpectedSources: []string{"doc-a.pdf"}}}
	fnA := fakeResults(map[string][]Result{"ZBK-9000": {{Source: "doc-a.pdf"}}})
	fnB := fakeResults(map[string][]Result{"ZBK-9000": {{Source: "other.pdf"}}})
	ab, err := RunAB(context.Background(), "kb1", cases, 5, fnA, fnB)
	if err != nil {
		t.Fatal(err)
	}
	if ab.A.RecallAtK != 1 || ab.B.RecallAtK != 0 {
		t.Fatalf("A/B 指标错误: A=%v B=%v", ab.A.RecallAtK, ab.B.RecallAtK)
	}
	if ab.Delta != 1 {
		t.Fatalf("Delta 应为 1，实际 %v", ab.Delta)
	}
}
