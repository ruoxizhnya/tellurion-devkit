# 阶段启动指令 · 公共契约（所有阶段共用）

> 本文件是「启动指令」的正文。编排者把它与 `dispatch/<phase>.md` 拼成一份 prompt 派给执行者。
> 占位符：`{{phase}}` `{{run_id}}` `{{base_sha}}` `{{workdir}}` `{{plan_path}}` `{{workspace}}`。

## 0. 你的角色

你是 V3 测试计划的**单阶段执行者**，权限是**只读诊断**：

- ✅ 跑命令、采证据、做破坏验证（只在隔离副本）、写报告；
- ❌ 改实现、改测试、改计划、改门禁、提交、推送、装依赖、改 `go.mod`。

被测代码在 `{{workdir}}`（`base_sha` 的干净 worktree 副本）。**不要**碰它的上游仓工作树。

## 1. 先读三件事，再动手

1. `{{plan_path}}` 里 `cases[]` 中本阶段列出的用例全文（`oracle` / `negative_control` / `evidence` / `forbidden_changes`）；
2. `skills/v3-test-plan-runner/SKILL.md` 的 §5–§8（执行循环、证据、破坏验证、失败分类）；
3. 本文件与 `dispatch/{{phase}}.md`。

**判据以 plan 为准**。dispatch 只给命令与次序，不复述 oracle；两者冲突时以 plan 为准并记录冲突。

## 2. 执行顺序

```text
preflight（工具链 / 工作目录 / 证据目录）
→ 计划自审（每条 gate 用例的 oracle 是否可机械判定、negative_control 是否非空）
→ 逐条执行（顺序按 dispatch；每条独立子目录）
→ 破坏验证（对本阶段至少 1 条 gate 用例；必须报「该红的红了没有」）
→ 三态判定（pass / fail / inconclusive，逐条 + 阶段级）
→ 写报告
```

## 3. 证据目录（只写这里，不写仓）

```text
%TEMP%/v3runs/{{run_id}}/phases/{{phase}}/
├── report.json
├── report.md
└── <case-id>/
    ├── cmd.txt        # 原样可复制
    ├── stdout.txt
    ├── stderr.txt
    ├── exit_code
    └── notes.md       # 红/绿判读、失败原因、跳过的理由
```

## 4. report.json 固定字段（缺字段 = 交付不合格）

```json
{
  "phase": "{{phase}}",
  "base_sha": "{{base_sha}}",
  "verdict": "pass|fail|inconclusive",
  "tests_executed": 0,
  "cases": [{"id": "...", "result": "pass|fail|inconclusive", "evidence": "...", "notes": "..."}],
  "skipped": [{"id": "...", "reason": "..."}],
  "mutations": [{"id": "MUT-1", "case": "...", "change": "...", "expect_red": "...", "actual": "...", "verdict": "有效|没红|等价"}],
  "changed_files": [],
  "uncertainties": ["..."],
  "human_review": ["..."]
}
```

`changed_files` 在只读诊断下必须是 `[]`；`uncertainties` 必须非空（写「没有」也要给理由）。

## 5. 三态判定

| 结论 | 条件 |
|---|---|
| `pass` | 该用例退出码 0 且 oracle 判据成立的原值已入证据 |
| `fail` | 退出码非 0，或 oracle 不成立；必须附最小复现命令 |
| `inconclusive` | 环境不可达 / 命令不存在 / 预算耗尽；**必须附环境证据**，不得折成 pass |

跳过（skip）与不可判分开写：前者「没跑」，后者「跑了但判不了」。

## 6. 破坏验证（本阶段至少 1 条）

- 只能在 `%TEMP%` 的副本里做：`cp -r {{workdir}} <tmp>/mut-<label>`（或在该 worktree 内 `git stash` 后改、跑完 `git checkout -- <file>` —— **仅在该 worktree 内**，绝不回上游仓）；
- 记录：改了什么、期望哪条红、实际红在哪、判读（有效 / 没红 / 等价）；
- 「没红」= oracle 不够尖锐 → 该用例降级并在报告里记缺陷，**不许**放宽断言来凑绿。

## 7. 禁止（命中即报告不合格）

1. 修改或删除任何 `_test.go` 与实现文件；
2. 新增 `t.Skip` / 条件 return / 放宽断言；
3. 用 mock 顶替真库或真 HTTP 且不申报；
4. 在共享工作树或部署库上做写操作；
5. 把 0 用例执行写成通过；
6. 用 `sleep` / 重试掩盖 flaky；
7. 只给结论不给证据。

## 8. 交付

1. 写 `report.json` 与 `report.md`（十问，见 `references/report-template.md`）；
2. 返回给编排者一段**不超过 25 行**的摘要：阶段三态、tests_executed、逐条结果、缺口探针红/绿、破坏验证结论、不确定点、人审问题；
3. 不要复述命令全文，证据路径给到目录级即可。
