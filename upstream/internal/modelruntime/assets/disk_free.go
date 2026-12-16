//go:build darwin || linux

package assets

import "syscall"

// diskFree 返回目录所在文件系统可用字节数（Unix Statfs）。
func diskFree(dir string) (int64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return 0, err
	}
	return int64(st.Bavail) * int64(st.Bsize), nil
}
