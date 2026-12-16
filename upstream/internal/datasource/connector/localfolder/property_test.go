package localfolder

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"pgregory.net/rapid"
)

// P-02 属性：任意新增/修改/删除序列后，游标文件集合与磁盘支持文件集合最终一致。
func TestProperty_EventualConsistency(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		root := t.TempDir()
		c := NewConnector()
		ctx := context.Background()
		var cur *types.SyncCursor
		var err error

		steps := rapid.IntRange(1, 12).Draw(rt, "steps")
		for i := 0; i < steps; i++ {
			op := rapid.IntRange(0, 2).Draw(rt, fmt.Sprintf("op-%d", i))
			id := rapid.IntRange(0, 5).Draw(rt, "file")
			rel := fmt.Sprintf("docs/f%d.md", id)
			abs := filepath.Join(root, filepath.FromSlash(rel))
			switch op {
			case 0, 1: // 新增或修改（内容长度变化 + mtime 递增，避开 mtime 精度限制）
				if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
					rt.Fatal(err)
				}
				content := strings.Repeat("x", rapid.IntRange(1, 64).Draw(rt, "len"))
				if err := os.WriteFile(abs, []byte(content), 0o644); err != nil {
					rt.Fatal(err)
				}
				stamp := time.Now().Add(time.Duration(i+1) * time.Second)
				if err := os.Chtimes(abs, stamp, stamp); err != nil {
					rt.Fatal(err)
				}
			case 2: // 删除（允许不存在）
				_ = os.Remove(abs)
			}
			_, cur, err = c.FetchIncremental(ctx, configFor(root), cur)
			if err != nil {
				rt.Fatalf("第 %d 轮同步失败: %v", i, err)
			}
		}

		onDisk := map[string]bool{}
		walkErr := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			if strings.HasSuffix(p, ".md") {
				rel, _ := filepath.Rel(root, p)
				onDisk["/"+filepath.ToSlash(rel)] = true
			}
			return nil
		})
		if walkErr != nil {
			rt.Fatal(walkErr)
		}

		decoded, err := decodeCursor(cur)
		if err != nil {
			rt.Fatal(err)
		}
		if len(decoded.Files) != len(onDisk) {
			rt.Fatalf("游标文件数 %d 与磁盘 %d 不一致: cursor=%v disk=%v",
				len(decoded.Files), len(onDisk), decoded.Files, onDisk)
		}
		for rel := range onDisk {
			if _, ok := decoded.Files[rel]; !ok {
				rt.Fatalf("磁盘文件 %s 未进入游标", rel)
			}
		}
	})
}
