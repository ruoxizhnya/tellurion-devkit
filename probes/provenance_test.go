package probes_test

// TP-G3-02 / V3A-03：订单必须能回溯到 V3 策略定义身份。
//
// 缺口事实（2026-12-08 审计）：`quant.run_provenance` 只记运行规格 / 数据集 / 工件 /
// 代码四份身份，没有任何一列回答「这次 run 用的是哪一版 StrategyDefinition」。
// 白皮书 §5.4 要求任何订单都能回溯到策略版本，缺这一列意味着「决策真相」链在 core 侧断裂。
//
// 本探针只判**形状**（结构体字段 + json 是否可省略 + storage 侧是否只是别名）：
// 形状是能写入的前提；「生产 run 是否真的写它」由人审负责，探针不越界宣称。

import (
	"testing"

	"tellurion-devkit/probes"
)

func TestProbe_RunProvenanceCarriesDefinitionIdentity(t *testing.T) {
	root, err := probes.TargetRepo("V3_TARGET_REPO", "../../tellurion")
	if err != nil {
		t.Skipf("inconclusive：%v", err)
	}

	fields, err := probes.StructFields(root, "pkg/persistence/types.go", "RunProvenanceRecord")
	if err != nil {
		t.Fatalf("读不到 RunProvenanceRecord：%v", err)
	}

	hash, ok := probes.HasJSONName(fields, "definition_hash")
	if !ok {
		t.Fatalf("V3A-03 未修复：RunProvenanceRecord 没有 json 名为 definition_hash 的字段。\n"+
			"订单无法回溯到策略定义身份。字段清单：%+v", fields)
	}
	if hash.Type != "string" {
		t.Fatalf("V3A-03：definition_hash 类型是 %s，期望 string（sha256 小写 hex）", hash.Type)
	}

	binding, ok := probes.HasJSONName(fields, "definition_binding")
	if !ok {
		t.Fatalf("V3A-03：有 definition_hash 却无 definition_binding —— 空串会被读成「已绑定」，"+
			"缺省事实无法表达。字段清单：%+v", fields)
	}
	if binding.Type != "string" {
		t.Fatalf("V3A-03：definition_binding 类型是 %s，期望 string（bound / unbound）", binding.Type)
	}
	if probes.HasOption(binding.JSONTag, "omitempty") {
		t.Fatalf("V3A-03：definition_binding 带 omitempty（tag=%q）—— 状态一旦可省略，"+
			"消费端无法区分「unbound」与「这版没有这个字段」", binding.JSONTag)
	}

	alias, err := probes.TypeIsAliasOf(root, "pkg/storage/run_provenance.go", "RunProvenanceRecord", "RunProvenanceRecord")
	if err != nil {
		t.Fatalf("读 storage 侧别名失败：%v", err)
	}
	if !alias {
		t.Fatalf("V3A-03：pkg/storage/run_provenance.go 里 RunProvenanceRecord 不是 persistence 的别名 —— " +
			"两边各定义一份结构体时，加字段会被类型系统放过（写入方读不到新列）")
	}
}
