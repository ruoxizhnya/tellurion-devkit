package probes_test

// TP-G4-05 / V3A-14：负结论必须是可表达、可归档的合法结果（仅表达层）。
//
// 缺口事实：没有「一个研究课题以负结论收口」的流水线判据；收口报告自述 M0
// `passed` 无真实触发。流水线层在 orchestration（跨仓，本仓不覆盖）——
// 本探针只对**可 require 的纯形状包**（tellurion-contracts）真实执行一次 marshal：
//   - overall_pass=false 与 pass_rate=0 必须出现在 JSON 里（不得被 omitempty 吞掉）；
//   - 非有限指标必须变成 null 并登记 undefined_metrics（带 reason），不得折成 0。
//
// 为什么这两条算「负结论可验收」：若 false 可被省略、缺值可被折成 0，
// 消费端就无法区分「策略没通过」「指标没算出来」「这版没这个字段」，
// 平台也就无法把「负结论」当作一种正式结论记账。

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/domain"
)

func TestProbe_NegativeConclusionIsRepresentable(t *testing.T) {
	rep := domain.WalkForwardReport{
		StrategyID: "diag-negative",
		Universe:   "all",
		// 负结论：两折都不通过。
		AvgTestSharpe: -1.32,
		PassRate:      0,
		OverallPass:   false,
		// 不可判：上游算出非有限值。
		AvgDegradation: math.NaN(),
	}

	raw, err := json.Marshal(rep)
	if err != nil {
		t.Fatalf("负结论报告 marshal 失败：%v —— 负结论必须是合法结果，不是错误", err)
	}
	body := string(raw)

	for _, want := range []string{`"overall_pass":false`, `"pass_rate":0`, `"avg_degradation":null`} {
		if !strings.Contains(body, want) {
			t.Fatalf("V3A-14：负结论/不可判没有明确表达，缺少 %s。\n实际：%s\n"+
				"false 被省略或 NaN 被折成 0 时，消费端无法区分「没通过」「没算出来」「没这个字段」",
				want, body)
		}
	}

	var got struct {
		OverallPass *bool    `json:"overall_pass"`
		PassRate    *float64 `json:"pass_rate"`
		Undefined   []struct {
			Metric string `json:"metric"`
			Reason string `json:"reason"`
		} `json:"undefined_metrics"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("反序列化失败：%v", err)
	}
	if got.OverallPass == nil || *got.OverallPass {
		t.Fatalf("overall_pass 读回来是 %v，期望显式 false", got.OverallPass)
	}
	if got.PassRate == nil || *got.PassRate != 0 {
		t.Fatalf("pass_rate 读回来是 %v，期望显式 0", got.PassRate)
	}

	found := false
	for _, u := range got.Undefined {
		if u.Metric != "avg_degradation" {
			continue
		}
		found = true
		if strings.TrimSpace(u.Reason) == "" {
			t.Fatalf("avg_degradation 被登记为未定义但 reason 为空 —— 不可判必须带原因")
		}
	}
	if !found {
		t.Fatalf("NaN 没有登记进 undefined_metrics（实际 %v）；缺值不得静默折成 0", got.Undefined)
	}

	t.Logf("表达层通过；流水线层判据在 orchestration（跨仓未覆盖）→ 该半记 inconclusive")
}
