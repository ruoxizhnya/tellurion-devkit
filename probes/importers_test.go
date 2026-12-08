package probes_test

// TP-G3-05 / V3A-10：生产导入者判定不得把 `_test.go` 算成消费者。
//
// 缺口事实：`internal/repoguard/package_wiring_test.go` 曾把「外部测试包 import」当成
// 「有生产导入者」，于是 `pkg/portfolio/rebalance` 看起来已接线，实际只有
// `e2e/v3m1/chain_test.go` 与它自己的测试在调用 —— 白皮书 §3.1 的
// 「信号→组合」「组合→订单」两跳在生产链上并不成立。
//
// 本探针**独立重算**（不复用护栏私有变量），因此护栏写错时本探针不会跟着错。

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"tellurion-devkit/probes"
)

func TestProbe_ProductionImportersExcludeTestPackages(t *testing.T) {
	root, err := probes.TargetRepo("V3_TARGET_REPO", "../../tellurion")
	if err != nil {
		t.Skipf("inconclusive：%v", err)
	}
	mod, err := probes.ModulePath(root)
	if err != nil {
		t.Fatalf("读 module path 失败：%v", err)
	}

	importedProd := map[string]bool{}
	importedByTest := map[string]bool{}
	candidates := map[string]bool{}

	walkErr := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".workbuddy-ai", "node_modules", "web", "testdata", "vendor":
				return filepath.SkipDir
			}
			rel, rerr := filepath.Rel(root, path)
			if rerr != nil {
				return rerr
			}
			rel = filepath.ToSlash(rel)
			if isCheckedTree(rel) && dirHasNonTestGo(path) {
				candidates[mod+"/"+rel] = true
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") {
			return nil
		}
		isTest := strings.HasSuffix(d.Name(), "_test.go")
		file, perr := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if perr != nil {
			return perr
		}
		for _, imp := range file.Imports {
			p, uerr := strconv.Unquote(imp.Path.Value)
			if uerr != nil || !strings.HasPrefix(p, mod+"/") {
				continue
			}
			if isTest {
				importedByTest[p] = true
			} else {
				importedProd[p] = true
			}
		}
		return nil
	})
	if walkErr != nil {
		t.Fatalf("扫描导入者失败：%v", walkErr)
	}

	// 「只有测试导入者」的集合，正是旧口径会被误判成「已接线」的那批。
	onlyTest := make([]string, 0, len(candidates))
	for p := range candidates {
		if !importedProd[p] && importedByTest[p] {
			onlyTest = append(onlyTest, p)
		}
	}
	sort.Strings(onlyTest)
	t.Logf("只有测试导入者的包（旧口径下会算成已接线）：%v", onlyTest)

	if len(onlyTest) == 0 {
		t.Fatalf("V3A-10 的场景不复现：不存在「只有测试导入者」的包。" +
			"这通常说明扫描口径错了（例如把 _test.go 也算成生产导入者），而不是缺口消失")
	}

	for _, p := range []string{mod + "/pkg/portfolio/rebalance", mod + "/pkg/portfolio/policy"} {
		if !candidates[p] {
			t.Fatalf("V3A-10：%s 不是 pkg/ 或 internal/ 下的候选包，探针口径需更新", p)
		}
		if !importedProd[p] {
			t.Fatalf("V3A-10 未修复：%s 没有生产导入者（仅测试导入=%v）。\n"+
				"实现完整但生产回测从不调用 —— 组合链两跳在生产链上不成立", p, importedByTest[p])
		}
	}
}

func isCheckedTree(rel string) bool {
	return rel == "pkg" || strings.HasPrefix(rel, "pkg/") ||
		rel == "internal" || strings.HasPrefix(rel, "internal/")
}

func dirHasNonTestGo(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		return true
	}
	return false
}
