// backend_stub.go — 默认后端占位（T-MODEL-07）。
// 真实 onnxruntime CGO 后端在资产包接入后启用（见 design 3.9）。
package onnx

import "fmt"

// loadBackend 当前返回明确的后端未接入错误，保证无库环境下降级语义可测。
func loadBackend(_ SessionConfig) (backend, error) {
	return nil, fmt.Errorf("onnxruntime 后端未接入：请安装模型运行时资产包（libonnxruntime）")
}
