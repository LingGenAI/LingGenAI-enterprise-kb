// session.go — ONNX 模型加载骨架（T-MODEL-07）。
// 真实推理依赖 onnxruntime 动态库（随模型资产包分发，见 lgk_assets.yaml）。
// 本文件仅定义加载接口与错误语义，便于在无库环境做接口测试与降级。
package onnx

import (
	"fmt"
	"os"
	"path/filepath"
)

// SessionConfig 模型加载配置。
type SessionConfig struct {
	ModelPath string // ONNX 模型文件路径（由 ModelAssets 提供）
	// Threads 推理线程数（CPU 有界工作池，默认 2，普通办公 PC 不抢占交互）。
	Threads int
}

// Session 模型会话（真实 onnxruntime 会话的封装点）。
type Session struct {
	cfg SessionConfig
	// impl 为具体 onnxruntime 后端（CGO 绑定），由 loadBackend 按构建环境提供。
	impl backend
}

type backend interface {
	Close() error
}

// NewSession 加载 ONNX 模型（模型文件不存在返回明确错误）。
func NewSession(cfg SessionConfig) (*Session, error) {
	if _, err := os.Stat(cfg.ModelPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("onnx 模型文件不存在: %s（请先通过 ModelAssets 下载/导入模型资产）", filepath.Clean(cfg.ModelPath))
	}
	if cfg.Threads <= 0 {
		cfg.Threads = 2
	}
	impl, err := loadBackend(cfg)
	if err != nil {
		return nil, err
	}
	return &Session{cfg: cfg, impl: impl}, nil
}

// Close 释放会话资源。
func (s *Session) Close() error {
	if s.impl != nil {
		return s.impl.Close()
	}
	return nil
}
