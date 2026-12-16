// single_instance.go — 桌面单实例锁（T-DESK-01，REQ-12）。
// 数据目录下 lock.pid 记录持有者；第二个实例检测到存活进程时返回错误并退出。
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// acquireSingleInstanceLock 在 dir 下创建单实例锁文件，返回释放函数。
// 已存在存活实例时返回错误（调用方应提示用户并退出）。
func acquireSingleInstanceLock(dir string) (release func() error, err error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	lockPath := filepath.Join(dir, "lock.pid")
	if raw, err := os.ReadFile(lockPath); err == nil {
		if pid, convErr := strconv.Atoi(strings.TrimSpace(string(raw))); convErr == nil && pid > 0 && pid != os.Getpid() {
			if processAlive(pid) {
				return nil, fmt.Errorf("另一个 LingGenAI 实例正在运行（PID %d），请先关闭后再启动", pid)
			}
		}
		// 陈旧锁（进程不存在）覆盖
	}
	if err := os.WriteFile(lockPath, []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil {
		return nil, err
	}
	return func() error {
		if raw, err := os.ReadFile(lockPath); err == nil && strings.TrimSpace(string(raw)) == strconv.Itoa(os.Getpid()) {
			return os.Remove(lockPath)
		}
		return nil
	}, nil
}

// processAlive 检测 PID 是否存活（Unix signal 0 探测）。
func processAlive(pid int) bool {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	return proc.Signal(syscall.Signal(0)) == nil
}
