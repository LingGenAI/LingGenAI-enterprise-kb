// offline.go — 离线模型包导入（zip + manifest + sha256，REQ-19.2）。
package assets

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// offlineManifest 离线包清单（zip 内 manifest.json）。
type offlineManifest struct {
	Assets []struct {
		Name   string `json:"name"`
		SHA256 string `json:"sha256"`
	} `json:"assets"`
}

// importOffline 从 zip 导入指定资产并校验（P-19：清单 sha256 与文件一致才可加载）。
func importOffline(zipPath, assetName, destPath, wantSHA256 string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()

	var manifest offlineManifest
	var assetFile *zip.File
	for _, f := range zr.File {
		switch f.Name {
		case "manifest.json":
			rc, err := f.Open()
			if err != nil {
				return err
			}
			defer rc.Close()
			if err := json.NewDecoder(rc).Decode(&manifest); err != nil {
				return fmt.Errorf("离线包清单损坏: %w", err)
			}
		default:
			if filepath.Base(f.Name) == assetName {
				assetFile = f
			}
		}
	}
	if assetFile == nil {
		return fmt.Errorf("离线包中未找到资产 %s", assetName)
	}
	// 清单校验：声明的 sha256 必须与期望一致（若有清单）
	for _, a := range manifest.Assets {
		if a.Name == assetName && a.SHA256 != wantSHA256 {
			return fmt.Errorf("离线包清单 sha256 与期望不一致")
		}
	}
	rc, err := assetFile.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, rc); err != nil {
		return err
	}
	return VerifyFileSHA256(destPath, wantSHA256)
}
