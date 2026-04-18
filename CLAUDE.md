# CLAUDE.md — adortb-clean-room

## 项目角色

九期服务：数据洁净室。隐私安全是最高优先级，任何代码变更都不得弱化差分隐私保护（降低噪声、绕过预算检查）。

## 关键函数与复杂度

| 函数 | 文件 | 复杂度 | 说明 |
|------|------|--------|------|
| `AddLaplaceNoise` | `privacy/differential.go` | O(1) | Laplace 机制，逆CDF采样 |
| `NoisyCount` | `privacy/differential.go` | O(1) | COUNT 噪声，结果取整≥0 |
| `BudgetManager.Consume` | `privacy/budget.go` | O(1) 写锁 | 原子扣减，不足则error |
| `KAnonymityFilter.Filter` | `privacy/k_anonymity.go` | O(R) | R=结果行数，合并抑制行 |
| `KAnonymityFilter.Validate` | `privacy/k_anonymity.go` | O(R) | 校验所有行 count≥k |

## 差分隐私实现规范

**严禁修改的约束：**
1. `epsilon <= 0` 时必须 panic（非 error），表示编程错误
2. `sensitivity <= 0` 时必须 panic
3. `NoisyCount` 结果**必须**裁剪到 ≥ 0（COUNT不能为负）
4. 每次查询**必须**先 `BudgetManager.Check()`，再 `Consume()`，再执行查询

**Laplace 采样方法：**
```go
// sampleLaplace 逆CDF法，无需外部库
u := rand.Float64() - 0.5       // u ∈ (-0.5, 0.5)
noise = -scale * sign(u) * log(1 - 2*|u|)
```
不要替换为其他采样方法，当前实现经过验证。

## 隐私预算管理规范

- `BudgetManager` 当前为内存实现，**生产环境必须改为数据库持久化**
- Key = `{RoomID, Date}` 每日自动分区，UTC时区
- `Remaining()` 使用 `math.Round(...*1e9)/1e9` 防止浮点精度问题
- 并发安全：写锁覆盖 `Check + Consume`（两步操作），不能分开

## k-匿名处理规范

- **全部行 count < k** → 返回 error，不返回任何数据
- **部分行 count < k** → 合并到 "Other" 组，不丢弃
- "Other" 组的 count 可能 ≥ k（合并后总量）
- `Validate` 用于已有结果的事后验证，不带副作用

## SQL 沙箱规范

允许的操作：
- `SELECT` + 聚合函数（COUNT, SUM, AVG, MIN, MAX）
- `GROUP BY`、`WHERE`、`HAVING`
- 简单的 `JOIN`（需在 `validator.go` 白名单）

禁止的操作：
- `SELECT *`（全量数据暴露）
- 无 `WHERE` 的大表扫描
- `UNION` / 子查询（可能绕过 k-匿名）
- `INSERT` / `UPDATE` / `DELETE` / `DROP`

## 审批工作流

`approval.go` 实现两步审批：
1. 广告主提交查询申请（pending 状态）
2. 数据提供方审批通过后方可执行
3. 审批日志不可删除（合规要求）

## 测试

```bash
go test -race ./...
go test -v ./internal/privacy/ -run TestLaplace
go test -v ./internal/privacy/ -run TestKAnonymity
go test -v ./internal/privacy/ -run TestBudget
go test -v ./internal/query/ -run TestValidator
```

关键测试：
- `privacy/differential_test.go` — 噪声分布符合 Laplace、epsilon=0 panic
- `privacy/k_anonymity_test.go` — 抑制逻辑、全抑制error、Other合并
- `privacy/budget_test.go` — 并发安全、超额消耗error、日重置
- `dataset/loader_test.go` — 数据集加载 + Schema 校验
- `room/approval_test.go` — 审批状态流转
