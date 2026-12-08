# 报告模板

两份产物：`report.md`（人读）与 `report.json`（机读）。**md 里的结论必须能从 json 复算**。

## 1. report.json 骨架

```json
{
  "run_id": "20261209T101500Z-G3-ab12cd3",
  "verdict": "inconclusive",
  "verdict_reason": "temp-db 不可达：connection refused",
  "phase": "G3",
  "tests_executed": 4,
  "cases": [
    {
      "id": "TP-G3-02",
      "layer": "integration-db",
      "env": "temp-db",
      "result": "pass",
      "evidence": "evidence/TP-G3-02/",
      "notes": "definition_binding=bound 时 hash 为 64 位 hex"
    }
  ],
  "skipped": [{"id": "TP-G3-04", "reason": "生产零导入者，需 isolated-stack 之外的接线判据"}],
  "mutations": [{"id": "MUT-1", "case": "TP-G3-02", "verdict": "有效"}],
  "changed_files": [],
  "uncertainties": ["R2 尚未提交，工作区脏，绿不可信"],
  "human_review": ["这列是否真的由生产 run 写？"]
}
```

字段纪律：

- `verdict` 三值：`pass` / `fail` / `inconclusive`；
- `tests_executed` 必须是实际执行条数；跳过的不计入；
- `uncertainties` 必须非空（写「没有」也要说明为什么确定）；
- `changed_files` 在 `allow_code_change=false` 时必须为空数组。

## 2. report.md 骨架（十问，缺一不合格）

```markdown
# V3 测试执行报告 — <run_id>

## 1. 结论
三态：<pass|fail|inconclusive>；理由：<一句话，inconclusive 必须给>

## 2. 变更面
- 测试文件：<列表或 none>
- 实现文件：<列表或 none（只读诊断应为 none）>

## 3. 环境
- commit / 分支 / 工作区是否干净
- go 版本、OS
- 库名（不含口令）、迁移版本
- 栈工程名、端口（isolated-stack）

## 4. 逐用例
| id | layer | env | 结果 | 证据 |
|---|---|---|---|---|

## 5. 执行与跳过
- tests_executed: N
- 跳过：id + 原因（逐条）

## 6. 覆盖率增量（可选）
- 变更面：…；总量：…

## 7. 破坏验证
| 变异 | 注入点 | 该红的用例 | 实际红在哪 | 判读 |

## 8. 是否动过既有断言 / 新增 skip / 新增 mock
- 断言：无 / 有（列出，并说明为何不是放宽）
- skip：无 / 有
- mock：无 / 有

## 9. 不确定点（必须非空）
- …

## 10. 建议人审的问题
1. …
```

## 3. 写法纪律

- 「通过」只能由 oracle 成立支撑，不能由「没报错」支撑；
- 未验证项（真栈 / 跨仓 / Tier 2）**单独成节**，不混入通过数；
- 跳过（skip）与不可判（inconclusive）分开写：前者是「没跑」，后者是「跑了但判不了」；
- 结论一旦是 `fail`，必须带最小复现命令（可复制执行）。
