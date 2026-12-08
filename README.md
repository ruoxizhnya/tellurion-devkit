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
├── AGENTS.md                     # 本仓边界与纪律（agent 先读这个）
├── skills/
│   └── v3-test-plan-runner/      # V3 测试计划的执行技能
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
        └── test-plan.yaml        # 机器可读计划（字段定义见 plan-schema.md）
```

## 怎么用

一次执行 = 一个 session + 一份计划 + 一个隔离环境：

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
| 首轮 3 条缺口探针（V3A-03 / V3A-10 / V3A-14 表达层） | 已跑：HEAD `f586d9f` 上 2 红 1 绿；工作树修复后 3 绿（F→P 成立） |
| 首轮执行（hermetic 腿，G0/G1/G3/G5 全量） | 未开始 |
| `temp-db` / `isolated-stack` 腿 | 未开始 |
| 度量与历史缺陷回放集 | 未开始 |
