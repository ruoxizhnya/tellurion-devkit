# 计划字段 schema

来源：`tellurion-docs:docs/design/v3-0-test-plan.md` §1.2。本文件只补「怎么校验」，不复述设计理由。

## 1. 文件骨架

```yaml
meta:
  plan_id: v3
  version: 0.1.0
  last_verified: 2026-12-09
  owner: core              # 默认执行仓
  phases_in_scope: [G0, G1, G3, G5]
cases:
  - id: TP-G0-01
    ...
```

## 2. 用例 12 字段

| 字段 | 类型 | 校验规则 |
|---|---|---|
| `id` | string | `^TP-G\d{1,2}-\d{2}$`，全文件唯一 |
| `goal` | string | 一句话，含可判定名词（值 / 状态码 / 行数 / hash） |
| `layer` | enum | `contract` / `unit` / `integration-db` / `e2e-inprocess` / `e2e-stack` / `nonfunctional` |
| `env` | enum | `hermetic` / `temp-db` / `isolated-stack`，必须与 `layer` 相容（见 §4） |
| `preconditions` | list[string] | 迁移版本、夹具、开关、工厂状态；无则写 `none` |
| `steps` | list[string] | 可执行动作：命令 / 调用点 / 请求 |
| `oracle` | string | 可机械判定的布尔条件；**禁止**「无异常」「看起来正常」 |
| `oracle_strength` | enum | `exact` > `invariant` > `differential` > `range` > `smoke` |
| `negative_control` | string | 「改坏成什么样 → 本条必红」；`smoke` 可填 `n/a` |
| `evidence` | list[string] | 要采集什么：exit code / junit / 日志片段 / 库内原值 / 指纹 |
| `forbidden_changes` | list[string] | 执行期间不得触碰的文件或符号（glob 或 `repo:path`） |
| `ci` | enum | `gate`（进默认套件）/ `diagnostic`（期望红，只做缺口证明） |
| `owner_gate` | mapping | `{required: bool, scope: string}`；`required=false` 时 `scope` 写 `none` |

## 3. 硬校验（脚本或人工逐条核）

1. `id` 唯一且匹配正则；
2. `oracle` 与 `oracle_strength` 相容：`smoke` 不得配 `exact`；`gate` 不得配 `smoke`；
3. `negative_control` 为空且 `oracle_strength != smoke` → 该条非法；
4. `ci: gate` 的用例必须给 `forbidden_changes`（至少包含被测实现文件所在的包路径）；
5. `ci: diagnostic` 的用例必须写明「缺口编号」（V3A-xx）与「修好后的期望」（可写在 `goal` 里）；
6. `env: temp-db` 必须给 `preconditions` 里的临时库与迁移版本；
7. `env: isolated-stack` 必须给栈工程名与端口。

## 4. layer ↔ env 相容表

| layer | 允许的 env |
|---|---|
| `contract` / `unit` | `hermetic` |
| `integration-db` | `temp-db` |
| `e2e-inprocess` | `hermetic` 或 `temp-db` |
| `e2e-stack` | `isolated-stack` |
| `nonfunctional` | `hermetic` 或 `temp-db` |

不相容即计划错，不是环境问题。

## 5. 单条示例

```yaml
- id: TP-G3-02
  goal: 订单能回溯到 V3 策略定义身份（definition_hash）
  layer: integration-db
  env: temp-db
  preconditions:
    - quant.run_provenance 已迁移到最新（含 definition_hash / definition_binding 两列）
    - 临时库，非部署库
  steps:
    - go test -tags=diagnostic ./e2e/v3diag/ -run TestGapProbe_ProvenanceCarriesDefinitionIdentity -v
  oracle: RunProvenanceRecord 同时具备 definition_hash 与二值 definition_binding；
         binding=bound 时 hash 为 64 位小写 hex；空 hash 只能以 unbound 出现
  oracle_strength: invariant
  negative_control: 删掉 definition_hash 列或允许 bound+空 hash → 本条红
  evidence: [junit, 字段清单输出, 临时库列名]
  forbidden_changes: [pkg/persistence/, pkg/storage/run_provenance.go]
  ci: diagnostic
  owner_gate: {required: true, scope: 审「这列是否真由生产 run 写入」，而非只在结构体里有字段}
```

## 6. 计划演进规则

- 用例只能**新增**或**提升强度**；降级必须走人审并记原因；
- 一个用例从 `diagnostic` 转 `gate` 的条件：缺口已修 + 反证成立 + 连续两次执行都为 pass；
- 删除用例要写明「为什么它验的东西不再存在」，否则视为放宽门禁。
