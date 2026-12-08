// Package probes 收容 V3 测试计划里 ci=diagnostic 的缺口探针。
//
// 与 core 仓 `e2e/` 下的诊断用例不同，本包**不 import 被测仓**（core 的 module path
// 是单段 `tellurion`，任何仓都无法 require 它），而是：
//   - 形状类判据：用 go/parser 读目标仓源码做静态断言；
//   - 行为类判据：只对可 require 的纯形状包（tellurion-contracts）真实执行。
//
// 目标仓路径由环境变量给出，缺省取同级目录：
//
//	V3_TARGET_REPO    默认 ../../tellurion（相对本包目录）
//
// 运行：go test ./probes/ -v
// 目标仓不存在 → Skip（在 runner 的三态里记 inconclusive，不算 pass）。
package probes

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// TargetRepo 解析被测仓根目录：环境变量优先，否则用 defaultDir（相对当前包目录）。
func TargetRepo(envKey, defaultDir string) (string, error) {
	dir := strings.TrimSpace(os.Getenv(envKey))
	if dir == "" {
		dir = defaultDir
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	st, err := os.Stat(abs)
	if err != nil || !st.IsDir() {
		return abs, fmt.Errorf("目标仓不存在：%s（可用环境变量 %s 指定）", abs, envKey)
	}
	return abs, nil
}

// ModulePath 读目标仓 go.mod 的 module 行。
func ModulePath(root string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[0] == "module" {
			return fields[1], nil
		}
	}
	return "", fmt.Errorf("%s/go.mod 里找不到 module 行", root)
}

// FieldInfo 是一个结构体字段的形状（只取判据需要的三项）。
type FieldInfo struct {
	Name    string
	Type    string
	JSONTag string // 已去掉引号，如 `definition_hash,omitempty`
}

// StructFields 在 relPath 里找名为 typeName 的结构体并返回其字段。
// 找不到文件 / 类型时返回错误，由调用方决定是 fail 还是 skip。
func StructFields(root, relPath, typeName string) ([]FieldInfo, error) {
	path := filepath.Join(root, filepath.FromSlash(relPath))
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", relPath, err)
	}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok || ts.Name.Name != typeName {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				continue
			}
			out := make([]FieldInfo, 0, len(st.Fields.List))
			for _, f := range st.Fields.List {
				tag := ""
				if f.Tag != nil {
					if unquoted, uerr := strconv.Unquote(f.Tag.Value); uerr == nil {
						tag = jsonTag(unquoted)
					}
				}
				typ := typeString(f.Type)
				for _, name := range f.Names {
					out = append(out, FieldInfo{Name: name.Name, Type: typ, JSONTag: tag})
				}
			}
			return out, nil
		}
	}
	return nil, fmt.Errorf("%s 里没有名为 %s 的结构体", relPath, typeName)
}

// TypeIsAliasOf 判断 relPath 里是否有 `type aliasName = <pkg>.<target>` 形式的别名。
func TypeIsAliasOf(root, relPath, aliasName, target string) (bool, error) {
	path := filepath.Join(root, filepath.FromSlash(relPath))
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		return false, fmt.Errorf("parse %s: %w", relPath, err)
	}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok || ts.Name.Name != aliasName || !ts.Assign.IsValid() {
				continue
			}
			if sel, ok := ts.Type.(*ast.SelectorExpr); ok && sel.Sel.Name == target {
				return true, nil
			}
		}
	}
	return false, nil
}

// HasJSONName 判断字段集合里是否存在 json 名为 name 的字段。
func HasJSONName(fields []FieldInfo, name string) (FieldInfo, bool) {
	for _, f := range fields {
		if jsonName(f.JSONTag) == name {
			return f, true
		}
	}
	return FieldInfo{}, false
}

// jsonTag 从整条 struct tag 里取出 json 的值。
func jsonTag(tag string) string {
	const key = `json:"`
	idx := strings.Index(tag, key)
	if idx < 0 {
		return ""
	}
	rest := tag[idx+len(key):]
	end := strings.IndexByte(rest, '"')
	if end < 0 {
		return ""
	}
	return rest[:end]
}

// jsonName 取 json tag 里的名字部分（去掉 ,omitempty 之类的选项）。
func jsonName(tag string) string {
	if idx := strings.IndexByte(tag, ','); idx >= 0 {
		return tag[:idx]
	}
	return tag
}

// HasOption 判断 json tag 是否带某个选项（如 omitempty）。
func HasOption(tag, opt string) bool {
	parts := strings.Split(tag, ",")
	for _, p := range parts[1:] {
		if strings.TrimSpace(p) == opt {
			return true
		}
	}
	return false
}

// typeString 把字段类型压成可比较的字符串（只覆盖判据需要的形状）。
func typeString(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return typeString(t.X) + "." + t.Sel.Name
	case *ast.StarExpr:
		return "*" + typeString(t.X)
	case *ast.ArrayType:
		return "[]" + typeString(t.Elt)
	default:
		return fmt.Sprintf("%T", expr)
	}
}
