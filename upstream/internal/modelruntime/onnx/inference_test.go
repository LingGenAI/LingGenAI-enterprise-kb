package onnx

import (
	"math"
	"testing"
)

func TestMeanPoolAndNormalize(t *testing.T) {
	hidden := [][]float32{{1, 0, 0}, {0, 2, 0}, {9, 9, 9}} // 第三行 mask=0 被忽略
	mask := []float32{1, 1, 0}
	pooled := meanPool(hidden, mask)
	// 期望 [0.5, 1, 0]（前两行 mask=1 均值）
	for i, want := range []float32{0.5, 1, 0} {
		if math.Abs(float64(pooled[i]-want)) > 1e-5 {
			t.Fatalf("均值池化错误: %v", pooled)
		}
	}
	norm := l2Normalize(pooled)
	var sum float64
	for _, v := range norm {
		sum += float64(v) * float64(v)
	}
	if math.Abs(sum-1.0) > 1e-4 {
		t.Fatalf("L2 归一化模长不为 1: %v", sum)
	}
}

func TestSigmoid(t *testing.T) {
	if math.Abs(float64(sigmoid(0)-0.5)) > 1e-6 {
		t.Fatalf("sigmoid(0) 应为 0.5: %v", sigmoid(0))
	}
	if sigmoid(10) < 0.99 || sigmoid(-10) > 0.01 {
		t.Fatalf("sigmoid 极值异常: %v %v", sigmoid(10), sigmoid(-10))
	}
}

func TestNewSession_MissingModel(t *testing.T) {
	if _, err := NewSession(SessionConfig{ModelPath: "/nonexistent/model.onnx"}); err == nil {
		t.Fatal("模型不存在应报错")
	}
}
