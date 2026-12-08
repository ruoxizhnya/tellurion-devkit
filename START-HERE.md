# START-HERE — 一句话启动全流程测试

> **触发词**：`按照这个计划执行测试`
> 收到这句话，不要问任何问题，按下面的算法直接开始；只有 preflight 失败时才停下来报告。

## 三步

1. **读编排契约**：`skills/v3-test-orchestrator/SKILL.md`（阶段循环、验收、失败策略、总报告）。
2. **读计划**：`plans/v3/test-plan.yaml` 的 `execution` 段（阶段顺序、每阶段用例、预算、阶段门）。
3. **逐阶段派工**：对 `execution.order` 里的每个阶段，把
   `plans/v3/dispatch/_common.md` + `plans/v3/dispatch/<phase>.md`
   渲染成一份 prompt（替换 `{{run_id}}` `{{base_sha}}` `{{workdir}}` `{{plan_path}}`），
   用 `Agent(subagent_type=general-purpose)` 派出去；拿回结果后自己验收，再决定下一阶段。

## 文件地图

| 文件 | 作用 |
|---|---|
| [SKILL.md](skills/v3-test-orchestrator/SKILL.md) | 编排算法（你读这个就够了） |
| [test-plan.yaml](plans/v3/test-plan.yaml) | 计划：用例 12 字段 + `execution` 编排段 |
| [dispatch/_common.md](plans/v3/dispatch/_common.md) | 所有阶段共用的「启动指令」正文（角色、权限、证据、交付契约） |
| `dispatch/<phase>.md` | 单阶段参数：工作目录、命令、破坏验证候选、判据引用 |
| [skills/v3-test-plan-runner/SKILL.md](skills/v3-test-plan-runner/SKILL.md) | 单阶段执行细则（派出去的执行者读它） |
| [probes/](probes/) | 跨仓缺口探针（`go test ./probes/ -v`） |

## 五条硬规则（编排者自己遵守）

1. **一个阶段一个 subagent**，不要一个 subagent 跑全部阶段（它没有上下文，也没有验收权）。
2. **在干净副本里跑**：`git worktree add <tmp>/wt-v3test-<run_id> <base_sha>`，所有阶段都在里面；
   跑完 `git worktree remove --force`。共享工作树里绝不改坏、绝不提交。
3. **只读诊断**：不修实现、不改测试、不放宽断言、不提交、不推送。失败转人审。
4. **三态**：`pass` / `fail` / `inconclusive`；`inconclusive` 必须带环境证据，**不得算通过**。
5. **验收靠证据，不靠自述**：`tests_executed > 0`、证据文件存在、`git diff` 里没有 `_test.go` 改动。

## 结束时你给人看什么

`%TEMP%/v3runs/<run_id>/report.md` 的十问 + 一张逐阶段三态表 + 未做项清单 + 人审问题。
**不要**说「测试全绿」——除非每个阶段都是 `pass` 且没有跳过项。
