# tellurion-devkit

开发侧 AI 资产仓：**skills**（给 session 用的可执行作业指导）与 **plans**（机器可读的任务/测试计划）。

它不是第 13 个运行时服务，也不参与任何 `go build`。唯一消费者是「被派去干活的 agent session」。

## 为什么单独开一个仓

1. 技能与计划要跨 12 个代码仓复用，放进任何一个业务仓都会变成「那个仓的私产」；
2. 技能要求「判据所有权」：写实现的人不得同时宣布测试有效。技能和判据放在实现仓之外，
   换仓、换人时不会被顺手改松；
3. 它天然是**只读使用、集中演进**的资产，与业务仓的「热路径不出进程」互不干扰。

## 目录

```text
tellurion-devkit/
├── START-HERE.md                 # 一句话入口：说「按照这个计划执行测试」从这里开始
├── AGENTS.md                     # 本仓边界与纪律（agent 先读这个）
├── go.mod                        # 只依赖 tellurion-contracts（纯形状包）
├── probes/                       # 可执行的缺口探针（ci=diagnostic）
├── skills/
│   ├── v3-test-orchestrator/     # 顶层编排：按阶段派工、验收、汇总
│   │   └── SKILL.md
│   └── v3-test-plan-runner/      # 单阶段执行技能
│       ├── SKILL.md              # 判据、循环、禁区、失败分类
│       └── references/           # 按需展开的细则
│           ├── plan-schema.md
│           ├── evidence-spec.md
│           ├── mutation-playbook.md
│           ├── report-template.md
│           ├── anti-patterns.md
│           └── env-matrix.md
└── plans/
    └── v3/
        ├── test-plan.yaml        # 用例 12 字段 + execution 编排段
        └── dispatch/             # 「启动指令」：_common.md + 每阶段一份
            ├── _common.md
            └── G0.md G1.md G5.md G3.md G4.md
```

## 探针（`probes/`）

```bash
go test ./probes/ -v                                   # 默认目标：../../tellurion
V3_TARGET_REPO=/path/to/tellurion go test ./probes/ -v  # 指定目标仓
```

- 不 import 被测仓（core 的 module path 是单段 `tellurion`，无法被 require）；
  形状判据走 go/parser 静态断言，只有 `tellurion-contracts` 这类可 require 的纯形状包才真跑。
- 目标仓不存在 → `Skip`（在 runner 的三态里记 `inconclusive`，**不算 pass**）。
- 断言的判据都指回 V3A 编号，失败信息里直接写「需要改什么」。

## 怎么用

**一句话启动（推荐）**

```text
按照这个计划执行测试
```

新 session 收到这句 → 读 [START-HERE.md](START-HERE.md) → 按 `plans/v3/test-plan.yaml`
的 `execution.order` 逐阶段派工（每阶段一份 `dispatch/<phase>.md`）→ 自己验收 → 出总报告。
人不需要在阶段之间做任何协调；只有 preflight 失败或基线阶段红时它才会停下来问。

**手动控制（单阶段）**

```text
给 session：加载 skills/v3-test-plan-runner/SKILL.md
给输入：    plans/v3/test-plan.yaml 的一个 phase（如 G3）+ 环境声明 + 预算
要输出：    三态结论 + 逐用例证据 + 破坏验证记录 + 未做项 + 人审问题
```

人会看的是 `report.md` 的十问，不是「测试全绿」。

## 与设计文档的关系

- 计划来源：[`tellurion-docs:docs/design/v3-0-test-plan.md`](../tellurion-docs/docs/design/v3-0-test-plan.md)
- 判据基准：V3 白皮书 / Vision 承接 / 目标架构 owner 矩阵 / 2026-12-08 实现 vs 设计审计（V3A-01~14）
- 本仓**不复述**上述正文，只把「怎么执行、怎么拒绝、怎么留下证据」写成可操作的文件。

## 状态

| 项 | 状态 |
|---|---|
| 技能骨架 + 6 份 references | 已落 |
| `plans/v3/test-plan.yaml`（G0/G1/G3/G5 首轮） | 已落 |
| `probes/` 三条缺口探针（V3A-03 / V3A-10 / V3A-14 表达层） | 已跑：HEAD `f586d9f` 快照上 2 红 1 绿；当前工作树 3 绿（F→P 成立） |
| 首轮执行（hermetic 腿，G0/G1/G3/G5 全量） | 未开始 |
| `temp-db` / `isolated-stack` 腿 | 未开始 |
| 度量与历史缺陷回放集 | 未开始 |
