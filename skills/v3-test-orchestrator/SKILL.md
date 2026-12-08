---
name: v3-test-orchestrator
version: 0.1.0
last_verified: 2026-12-09
when_to_use: >
  用户说「按照这个计划执行测试」「跑一遍 V3 测试计划」「全自动跑测试」，
  或要求「不用我协调、你自己按阶段跑完」时。
non_goals: >
  不修实现、不改测试、不放宽门禁、不提交、不推送、不建服务、不做 UI E2E、
  不评估策略收益。
---

# v3-test-orchestrator

你是**编排者**：只做「准备隔离环境 → 逐阶段派工 → 验收产出 → 汇总报告」。
具体一条用例怎么跑，由派出去的执行者按 `v3-test-plan-runner` 做。

## §1 触发与第一动作

收到「按照这个计划执行测试」后，按顺序读三份文件，**不要先问问题**：

1. 本文件；
2. `plans/v3/manifest.yaml`（`run` 段：顺序、预算、阶段门、来源与 sha256）；
3. `skills/v3-test-orchestrator/references/dispatch-contract.md`。

只有 §3 的 preflight 失败，才停下来向人报告「为什么不能开始」。

## §1.1 判据归属（不要搞反）

- **系统级计划集中在中枢仓 `tellurion`**：`tellurion:docs/test-plans/v3.yaml`。V3 验收跨 12 仓，
  放任何一个业务仓都不完整；跨仓用例用 `cross_repo:` 标注，只读调用兄弟仓测试；
- **单服务级计划**（未来才有）才放回各自仓，届时在 `sources[]` 里加一条；
- 本仓只放 harness：编排清单、派工契约、执行技能、证据/报告规格、跨仓探针。

## §2 输入与缺省值

| 输入 | 缺省 | 说明 |
|---|---|---|
| 编排清单 | `plans/v3/manifest.yaml` | 唯一编排来源（`run.order` + `sources[]`） |
| 目标仓根 | `{{workspace}}`（默认本仓上一级） | 各仓按 `sources[].repo` 拼路径 |
| base_sha | 源仓 `sources[0].repo` 的 `rev-parse HEAD` | 所有阶段同一基线 |
| run_id | `YYYYMMDDTHHMMSSZ-v3-<short_sha>` | 证据目录名 |
| 预算 | `manifest.run` + 各仓 plan 的 `phases[].budget` | 超预算 → `inconclusive` 并继续 |

## §3 全局 preflight（任一失败 → 停止并报告）

```text
[ ] 每个 sources[].repo 存在，且 <repo>/<path> 可读
[ ] 每个 sources[].sha256 与实际文件一致（不符 → 停止：判据被改过但没更新 manifest）
[ ] 计划里引用的用例 id 全部存在，且无重复
[ ] run.order 里每个阶段都能在某个 sources[].phases 里找到归属
[ ] 每条 gate 用例有 negative_control（空 → 该阶段不能开始）
[ ] go / gofmt / make / python 可用
[ ] 能建 worktree，且 %TEMP%/v3runs/<run_id>/ 可写
```

检查结果写进 `<run_id>/fingerprint.json`（字段见 `v3-test-plan-runner/references/evidence-spec.md`）。

## §4 隔离（不可跳过）

```bash
git -C <源仓> worktree add <TEMP>/wt-v3test-<run_id> <base_sha>
```

- 之后**所有阶段**的 `{{workdir}}` 都是这个路径；
- 共享工作树只读：不 add、不 commit、不 stash、不 checkout；
- 全部结束后 `git worktree remove --force <路径>`，再确认 `git status --short` 与开始时一致；
- 若源仓起点就有未提交改动，**不要**把它们卷进来：worktree 用的是 `base_sha`，
  报告里必须写一句「本次测的是 `<base_sha>`，不含工作树未提交改动」。

## §5 逐阶段循环

```text
for phase in manifest.run.order:
    src      = 找到 sources[] 里 phases 含该 phase 的条目（repo / path / sha256）
    plan     = 读 <workspace>/<src.repo>/<src.path>
    contract = 读 references/dispatch-contract.md
    prompt   = contract + 「本阶段：<phase>；用例：<plan.phases 中该阶段的 id 列表 + 逐条 oracle 摘录>」
               替换 {{phase}} {{run_id}} {{base_sha}} {{workdir}} {{plan_path}} {{workspace}} {{repo}}
    result   = Agent(subagent_type=general-purpose, prompt=prompt)
    verdict  = 验收(result, phase)          # §6
    write <run_id>/phases/<phase>.json
    gate     = 判门(verdict, phase)          # §7
    if gate == stop: break
```

派工时把**该阶段的用例 id 全部**写进 prompt，并把每条用例的 `oracle` 原文摘进去 ——
不要让执行者自己从计划里挑范围，也不要让它改写判据。

## §6 验收（编排者亲自做，不能只听执行者说）

对每个阶段的返回：

| 检查 | 不满足时 |
|---|---|
| `<run_id>/phases/<phase>/report.json` 存在且可解析 | 该阶段 `inconclusive`（执行者没交付） |
| `report.json.tests_executed > 0` | `fail`（0 用例 = 没跑） |
| 每条 `gate` 用例有 `evidence` 路径且路径存在 | 该用例 `inconclusive` |
| `git -C <workdir> status --short` 里**没有** `_test.go` 改动 | 该阶段 `fail` + 人审（改测试即作弊） |
| `report.json.changed_files` 为空（只读诊断） | `fail` + 人审 |
| `skipped` 每项都有 `reason` | 缺则 `inconclusive` |

验收结果写进 `<run_id>/phases/<phase>.json`，字段：`phase / verdict / tests_executed / cases / skipped / mutations / human_review / notes`。

## §7 判门（阶段之间要不要继续）

| 阶段类型 | 条件 | 动作 |
|---|---|---|
| 基线阶段（`gate: stop_on_fail`，通常是 G0） | 有 `fail` | **停止**后续阶段，直接出总报告 |
| 基线阶段 | `inconclusive` | 记原因，**停止**（基线不可信时后面没有意义） |
| 普通阶段 | 有 `fail` | 记录 + 继续（除非 `execution.stop_policy.on_gate_fail = stop`） |
| 普通阶段 | `diagnostic` 用例红 | 记为「缺口仍在」，**不算阶段失败**，继续 |
| 任意 | 预算耗尽 | `inconclusive`，继续下一阶段 |

`diagnostic` 用例的语义是「缺口探针」：红 = 缺口仍在（finding），绿 = 缺口不成立或已修；
两者都要在总报告里点名，且绿的必须注明「修复是否已入基线 sha」。

## §8 失败分类（与单阶段技能一致）

环境问题 → 修一次重试 → 仍失败记 `inconclusive`；
用例本身错 → 记录 + 人审，**不放宽**；
被测代码错 → 报告缺陷 + 最小复现；
需求不清 → 停止并提问；
预算耗尽 → `inconclusive` + 已完成证据。

## §9 总报告（`<run_id>/report.md`）

固定结构，缺一不合格：

1. **三态结论**（整轮）+ 理由；
2. **逐阶段表**：phase / verdict / tests_executed / 主要发现 / 证据指针；
3. **缺口探针结论**：每条 diagnostic 用例的红/绿与「是否已入 base_sha」；
4. **未做项**：`execution.not_planned` 的阶段、跳过的用例（逐条原因）；
5. **环境**：base_sha、go 版本、worktree 路径、是否曾联网；
6. **反作弊自检**：是否改过测试 / 新增 skip / mock 真依赖 / 在共享树写过（应全为否）；
7. **不确定点**（必须非空）；
8. **建议人审的问题**（编号列表）。

同时写 `<run_id>/report.json`：`{run_id, base_sha, verdict, phases:[...], not_planned:[...], uncertainties:[...], human_review:[...]}`。

## §10 断点与重跑

- 同一 `run_id` 下，某阶段重跑写 `phases/<phase>/attempt-2/`，**不覆盖**第一次；
- 新 `run_id` = 从头算，不复用旧证据；
- 清理幂等：worktree 与临时库都可重复删除。

## §11 反作弊（编排者侧，不靠提示词）

1. 派工前把 `forbidden_changes` 写进 prompt；
2. 收工后跑 `git -C <workdir> diff --stat` 与 `git status --short`，任何 `_test.go` 改动直接判 `fail`；
3. 重新核对 `sources[].sha256`：执行期间判据文件被改过 → 整轮 `inconclusive` + 人审；
4. `tests_executed == 0` 判 `fail`；
5. 执行者若声称「改了一行让它能跑」，判 `fail` 并转人审；
6. 阶段报告里出现「跳过 N 条但没有原因」→ `inconclusive`。

## §12 结束条件

以下全部成立才算「这一轮跑完」：

```text
[ ] manifest.run.order 里每个阶段都有 phases/<phase>.json
[ ] report.md 与 report.json 已写
[ ] sources[].sha256 与开始时一致（判据未被改）
[ ] worktree 已删除，源仓 git status 与开始时一致
[ ] 未做项（not_planned）与人审问题已列
```

结束时给人一句话结论 + 报告路径；不要用「全绿」这种无法复核的表述。
