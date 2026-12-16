// Package modelruntime 管理本地模型运行时与模型资产（REQ-17/19）。
// 子模块规划：runtime（Ollama/vLLM 探测与按用途路由）、assets（模型资产
// 清单/下载/离线导入/SHA256 校验）、onnx（LITE 内嵌 Embedding/Rerank 推理）。
package modelruntime
