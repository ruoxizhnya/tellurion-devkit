package probes_test

// TP-G11-02：未触发能力不得偷偷落地。
//
// 白皮书纪律：Tier 2（GBDT/DL / 生成式 / 路由 / 蒸馏）与生成式特征的
// 「知识截止隔离」都必须先过设计 §3 的进入闸门、先落契约，才允许出现实现。
// 今天的事实是「零落点」；没有判据时，任何人引入 ML 依赖或 KnowledgeCutoff
// 形状都不会被拦住。
//
// 本探针只做两件**结构性**断言（不评价模型质量）：
//   1. 目标仓 go.mod 不得 require 已知 ML 框架；
//   2. 非测试 Go 源码不得出现 KnowledgeCutoff / Distill 标识符。
// 出现即红：那意味着必须先有预注册证据与契约，而不是先有实现。

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tellurion-devkit/probes"
)

var forbiddenMLDeps = []string{
	"lightgbm",
	"xgboost",
	"onnxruntime",
	"gorgonia",
	"tensorflow",
	"pytorch",
	"libtorch",
	"catboost",
}

func TestProbe_UntriggeredCapabilitiesHaveNoLanding(t *testing.T) {
	root, err := probes.TargetRepo("V3_TARGET_REPO", "../../tellurion")
	if err != nil {
		t.Skipf("inconclusive：%v", err)
	}

	gomod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatalf("读 go.mod 失败：%v", err)
	}
	lowerMod := strings.ToLower(string(gomod))
	for _, dep := range forbiddenMLDeps {
		if strings.Contains(lowerMod, dep) {
			t.Fatalf("TP-G11-02 红：go.mod 引入了 ML 框架 %q —— Tier 2 必须先过设计 §3 闸门并落契约，不得先接线", dep)
		}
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
			case ".git", ".workbuddy-ai", "node_modules", "vendor", "testdata", "dist":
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
			switch decl := n.(type) {
			case *ast.TypeSpec:
				if hitsUntriggered(decl.Name.Name) {
					violations = append(violations, fmt.Sprintf("%s：类型 %s", rel, decl.Name.Name))
				}
			case *ast.FuncDecl:
				if decl.Name != nil && hitsUntriggered(decl.Name.Name) {
					violations = append(violations, fmt.Sprintf("%s：函数 %s", rel, decl.Name.Name))
				}
			case *ast.ValueSpec:
				for _, id := range decl.Names {
					if hitsUntriggered(id.Name) {
						violations = append(violations, fmt.Sprintf("%s：标识符 %s", rel, id.Name))
					}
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
		t.Fatalf("扫描自证失败：只扫到 %d 个非测试 Go 文件（下限 %d）—— 探针不得空转恒绿",
			scanned, minScanned)
	}
	if len(violations) > 0 {
		t.Fatalf("TP-G11-02 红：出现未触发能力的实现落点（必须先有预注册证据与契约）：\n%s",
			strings.Join(violations, "\n"))
	}
	t.Logf("扫描 %d 个非测试 Go 文件；无 ML 依赖、无 KnowledgeCutoff / Distill 标识符", scanned)
}

func hitsUntriggered(name string) bool {
	lower := strings.ToLower(name)
	return strings.Contains(lower, "knowledgecutoff") || strings.Contains(lower, "distill")
}
