// downloader.go — 模型资产三通道获取（T-MODEL-06，REQ-19.2）：
// ① 内置校验 ② 在线下载（Range 断点续传 + 磁盘空间预检）③ 离线包导入。
package assets

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// VerifyLocal 内置资产校验（P-19：sha256 不匹配拒绝加载）。
func VerifyLocal(path, wantSHA256 string) error {
	return VerifyFileSHA256(path, wantSHA256)
}

// CheckDiskSpace 磁盘空间预检（需要 size+10% 余量）。
func CheckDiskSpace(dir string, needBytes int64) error {
	free, err := freeBytes(dir)
	if err != nil {
		return err
	}
	need := needBytes + needBytes/10
	if free < need {
		return fmt.Errorf("磁盘空间不足：需要约 %d MB，可用 %d MB", need>>20, free>>20)
	}
	return nil
}

// Download 下载资产到目标路径（支持 Range 断点续传；完成后 SHA256 校验）。
func Download(ctx context.Context, client *http.Client, url, destPath, wantSHA256 string, size int64) error {
	if err := CheckDiskSpace(filepath.Dir(destPath), size); err != nil {
		return err
	}
	var offset int64
	if info, err := os.Stat(destPath); err == nil {
		offset = info.Size()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	// 不支持续传且已有部分文件时重新下载
	if offset > 0 && resp.StatusCode != http.StatusPartialContent {
		offset = 0
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("download http %d", resp.StatusCode)
	}
	flag := os.O_CREATE | os.O_WRONLY
	if offset > 0 {
		flag |= os.O_APPEND
	} else {
		flag |= os.O_TRUNC
	}
	f, err := os.OpenFile(destPath, flag, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := io.Copy(f, resp.Body); err != nil {
		return err
	}
	return VerifyFileSHA256(destPath, wantSHA256)
}

// ImportOffline 离线包导入（zip 内含资产文件与 sha256 清单），校验后落盘。
func ImportOffline(zipPath, assetName, destPath, wantSHA256 string) error {
	return importOffline(zipPath, assetName, destPath, wantSHA256)
}

// freeBytes 返回目录所在文件系统可用字节数。
func freeBytes(dir string) (int64, error) {
	return diskFree(dir)
}
