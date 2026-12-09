package probes_test

// TP-G8-01：只读行情 SQL 必须显式带 `market.` 限定。
//
// 缺口事实（2026-12-08 真栈实测）：本仓不设 `search_path`，裸表名会落到
// `public`——部署库里 `public.ohlcv_daily_qfq` 是 D4 搬迁留下的空壳（0 行），
// 症状是「不报错、静默返回空 bar」。既有代码已全部改为 `market.` 限定，
// 但**没有判据**拦住下一次退回裸名。
//
// 本探针独立扫描目标仓的非测试 Go 源码里的 SQL 字符串字面量：
// 四张只读表（ohlcv_daily_qfq / ohlcv_minute / stock_sector_map / market_activity）
// 在 SQL 语境中出现时必须带 `market.` 前缀。扫描文件数有自证下限，
// 避免「零文件扫描恒绿」。

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"tellurion-devkit/probes"
)

var marketReadTables = []string{
	"ohlcv_daily_qfq",
	"ohlcv_minute",
	"stock_sector_map",
	"market_activity",
}

func TestProbe_MarketSQLIsSchemaQualified(t *testing.T) {
	root, err := probes.TargetRepo("V3_TARGET_REPO", "../../tellurion")
	if err != nil {
		t.Skipf("inconclusive：%v", err)
	}

	const minScanned = 20
	scanned := 0
	var violations []string

	walkErr := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".workbuddy-ai", "node_modules", "vendor", "testdata", "dist", "reports":
				return filepath.SkipDir
			}
			return nil
		}
		name := d.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		f, perr := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if perr != nil {
			return nil
		}
		scanned++
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			rel = path
		}
		rel = filepath.ToSlash(rel)

		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			raw, uerr := strconv.Unquote(lit.Value)
			if uerr != nil || !looksLikeSQL(raw) {
				return true
			}
			for _, table := range marketReadTables {
				for idx := 0; ; {
					i := strings.Index(raw[idx:], table)
					if i < 0 {
						break
					}
					at := idx + i
					idx = at + len(table)
					if at >= len("market.") && raw[at-len("market."):at] == "market." {
						continue
					}
					violations = append(violations, fmt.Sprintf(
						"%s：%q 未带 market. 前缀（片段：%s）", rel, table, snippet(raw, at)))
				}
			}
			return true
		})
		return nil
	})
	if walkErr != nil {
		t.Fatalf("扫描目标仓失败：%v", walkErr)
	}
	if scanned < minScanned {
		t.Fatalf("扫描自证失败：只扫到 %d 个非测试 Go 文件（下限 %d）—— 探针必须能真的看到源码，不能空转恒绿",
			scanned, minScanned)
	}
	if len(violations) > 0 {
		t.Fatalf("TP-G8-01 红：%d 处行情 SQL 未带 market. 限定（裸名会落到 public 空壳、静默读空）：\n%s",
			len(violations), strings.Join(violations, "\n"))
	}
	t.Logf("扫描 %d 个非测试 Go 文件；四张只读表的 SQL 引用全部带 market. 前缀", scanned)
}

func looksLikeSQL(s string) bool {
	up := strings.ToUpper(s)
	for _, kw := range []string{"SELECT", "FROM", "JOIN", "INSERT", "UPDATE", "DELETE"} {
		if strings.Contains(up, kw) {
			return true
		}
	}
	return false
}

func snippet(s string, at int) string {
	start := at - 24
	if start < 0 {
		start = 0
	}
	end := at + 48
	if end > len(s) {
		end = len(s)
	}
	return strings.ReplaceAll(s[start:end], "\n", " ")
}
