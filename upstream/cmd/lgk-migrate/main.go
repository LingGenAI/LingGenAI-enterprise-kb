// lgk-migrate — LITE→ENT 数据迁移命令行工具（T-VER-03）。
// 用法：
//   lgk-migrate export <dataDir> <out.zip>   导出数据目录为迁移包
//   lgk-migrate import <in.zip> <destDir>    导入并校验一致性（输出校验报告）
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/Tencent/WeKnora/internal/migration"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "用法: lgk-migrate export <dataDir> <out.zip> | lgk-migrate import <in.zip> <destDir>")
		os.Exit(2)
	}
	cmd, src, dest := os.Args[1], os.Args[2], os.Args[3]
	switch cmd {
	case "export":
		if err := migration.Export(src, dest); err != nil {
			fmt.Fprintln(os.Stderr, "导出失败:", err)
			os.Exit(1)
		}
		fmt.Println("导出完成:", dest)
	case "import":
		rep, err := migration.Import(src, dest)
		if err != nil {
			fmt.Fprintln(os.Stderr, "导入失败:", err)
			os.Exit(1)
		}
		raw, _ := json.MarshalIndent(rep, "", "  ")
		fmt.Println(string(raw))
		if len(rep.Failed) > 0 {
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "未知子命令:", cmd)
		os.Exit(2)
	}
}
