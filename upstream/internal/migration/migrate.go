// Package migration LITE→ENT 数据迁移工具（T-VER-03，REQ-21.4）。
// 导出数据目录为 zip 包（含 SHA256 清单），导入时逐文件校验一致性，
// 覆盖文档/索引/术语/语义层/报表/授权配置（均位于数据目录内）。
package migration

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ManifestEntry 单文件清单项。
type ManifestEntry struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

// Manifest 迁移包清单。
type Manifest struct {
	Version int             `json:"version"`
	Files   []ManifestEntry `json:"files"`
}

// Report 导入校验报告。
type Report struct {
	Total    int      `json:"total"`
	Verified int      `json:"verified"`
	Failed   []string `json:"failed"`
}

// Export 将数据目录导出为 zip 迁移包（含 manifest.json 清单）。
func Export(dir, outZip string) error {
	files, err := collectFiles(dir)
	if err != nil {
		return err
	}
	out, err := os.Create(outZip)
	if err != nil {
		return err
	}
	defer out.Close()
	zw := zip.NewWriter(out)
	defer zw.Close()

	manifest := Manifest{Version: 1}
	for _, rel := range files {
		full := filepath.Join(dir, rel)
		entry, err := fileEntry(rel, full)
		if err != nil {
			return err
		}
		manifest.Files = append(manifest.Files, entry)
		w, err := zw.Create(rel)
		if err != nil {
			return err
		}
		body, err := os.ReadFile(full)
		if err != nil {
			return err
		}
		if _, err := w.Write(body); err != nil {
			return err
		}
	}
	raw, _ := json.MarshalIndent(manifest, "", "  ")
	mw, err := zw.Create("manifest.json")
	if err != nil {
		return err
	}
	_, err = mw.Write(raw)
	return err
}

// Import 解压迁移包到目标目录并逐文件校验 SHA256（防篡改/防不完整迁移）。
func Import(zipPath, destDir string) (*Report, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	var manifest Manifest
	for _, f := range zr.File {
		if f.Name == "manifest.json" {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()
			if err := json.NewDecoder(rc).Decode(&manifest); err != nil {
				return nil, fmt.Errorf("迁移包清单损坏: %w", err)
			}
		}
	}
	if len(manifest.Files) == 0 {
		return nil, fmt.Errorf("迁移包缺少 manifest.json")
	}

	rep := &Report{}
	// 先解压全部文件，再逐文件校验
	filesInZip := map[string]*zip.File{}
	for _, f := range zr.File {
		filesInZip[f.Name] = f
	}
	for _, entry := range manifest.Files {
		rep.Total++
		rel := filepath.Clean(entry.Path)
		if strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
			rep.Failed = append(rep.Failed, entry.Path+"（非法路径）")
			continue
		}
		f, ok := filesInZip[entry.Path]
		if !ok {
			rep.Failed = append(rep.Failed, entry.Path+"（包内缺失）")
			continue
		}
		rc, err := f.Open()
		if err != nil {
			rep.Failed = append(rep.Failed, entry.Path)
			continue
		}
		body, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			rep.Failed = append(rep.Failed, entry.Path)
			continue
		}
		sum := sha256.Sum256(body)
		if hex.EncodeToString(sum[:]) != entry.SHA256 {
			rep.Failed = append(rep.Failed, entry.Path+"（SHA256 不匹配）")
			continue
		}
		dest := filepath.Join(destDir, rel)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(dest, body, 0o600); err != nil {
			return nil, err
		}
		rep.Verified++
	}
	return rep, nil
}

func collectFiles(dir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if rel == "lock.pid" { // 运行期锁文件不迁移
			return nil
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	return files, err
}

func fileEntry(rel, full string) (ManifestEntry, error) {
	body, err := os.ReadFile(full)
	if err != nil {
		return ManifestEntry{}, err
	}
	sum := sha256.Sum256(body)
	return ManifestEntry{Path: rel, SHA256: hex.EncodeToString(sum[:]), Size: int64(len(body))}, nil
}
