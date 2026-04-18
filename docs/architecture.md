# Architecture — adortb-clean-room

## 系统概览

```
广告主                        数据提供方
    │                              │
    │ 上传数据集                    │ 上传数据集
    ▼                              ▼
┌────────────────────────────────────────────────┐
│              Clean Room Service                 │
│                                                 │
│  ┌──────────┐  ┌──────────┐  ┌──────────────┐ │
│  │ Dataset  │  │  Query   │  │   Approval   │ │
│  │ Loader   │  │ Validator│  │   Workflow   │ │
│  └────┬─────┘  └────┬─────┘  └──────┬───────┘ │
│       │             │               │           │
│  ┌────▼─────────────▼───────────────▼────────┐ │
│  │              SQL Sandbox Executor          │ │
│  └─────────────────────┬──────────────────────┘ │
│                        │                         │
│  ┌─────────────────────▼──────────────────────┐ │
│  │           Privacy Layer                     │ │
│  │  ┌──────────────┐  ┌────────────────────┐  │ │
│  │  │ Differential │  │   k-Anonymity      │  │ │
│  │  │  Privacy     │  │   Filter           │  │ │
│  │  │ (Laplace)    │  │                    │  │ │
│  │  └──────┬───────┘  └────────┬───────────┘  │ │
│  │         │                   │               │ │
│  │  ┌──────▼───────────────────▼───────────┐  │ │
│  │  │        Budget Manager (ε/day)         │  │ │
│  │  └─────────────────────────────────────┘  │ │
│  └─────────────────────────────────────────── ┘ │
└────────────────────────────────────────────────┘
    │
    ▼
加噪声、k-匿名后的查询结果（对双方）
```

## 查询执行流程

```
广告主 POST /v1/rooms/:id/query
    │
    ▼
┌──────────────────────────────────────────────────────┐
│                 Query Execution Pipeline              │
│                                                       │
│  Step 1: Approval Check                              │
│    approval.IsApproved(queryID) → must be approved   │
│                                                       │
│  Step 2: SQL Validation                              │
│    validator.Validate(sql) → 白名单检查               │
│    禁止 SELECT *、写操作、危险子查询                   │
│                                                       │
│  Step 3: Budget Check                                │
│    BudgetManager.Check(roomID, epsilon_required)     │
│    剩余预算不足 → 拒绝，返回 error                    │
│                                                       │
│  Step 4: SQL Execution                               │
│    sql_sandbox.Execute(sql) → raw []ResultRow         │
│                                                       │
│  Step 5: k-Anonymity Filter                          │
│    KAnonymityFilter.Filter(rows) →                   │
│      全抑制 → error                                   │
│      部分抑制 → 合并为 "Other"                        │
│                                                       │
│  Step 6: Differential Privacy Noise                  │
│    for each row:                                      │
│      NoisyCount(count, epsilon)                      │
│    BudgetManager.Consume(roomID, epsilon)            │
│                                                       │
│  Step 7: Return Results                              │
└──────────────────────────────────────────────────────┘
    │
    ▼
加噪声 + k-匿名结果（不含原始数据）
```

## 审批工作流时序图

```
广告主            API Handler       Approval          数据提供方
   │                  │                │                  │
   │─ POST /query ───►│                │                  │
   │                  │─ Create(pending)─────────────────►│
   │◄── {status: pending} ─│          │                  │
   │                  │                │─ 审核通知 ───────►│
   │                  │                │                  │─ POST /approve
   │                  │                │◄── approved ─────│
   │─ POST /query/exec►│                │                  │
   │                  │─ IsApproved? ──►│                  │
   │                  │◄── true ────────│                  │
   │                  │  [执行查询流程] │                  │
   │◄── 加噪声结果 ────│                │                  │
```

## 隐私保护模型图

```
原始查询结果：
  age_group | count
  ─────────────────
  18-24     │  150    ← count ≥ k=5 ✓
  25-34     │  380    ← count ≥ k=5 ✓
  35-44     │    3    ← count < k=5 → 抑制
  45-54     │    1    ← count < k=5 → 抑制

k-匿名后：
  age_group | count
  ─────────────────
  18-24     │  150
  25-34     │  380
  Other     │    4    ← 合并抑制行

差分隐私后（ε=0.5）：
  age_group | noisy_count
  ───────────────────────
  18-24     │  152        ← 150 + Laplace(0, 2)
  25-34     │  378
  Other     │    4        ← 小组不加噪（已模糊）
```

## 数据输入输出

### 输入

| 数据 | 格式 | 说明 |
|------|------|------|
| 数据集 | CSV / Parquet | 广告主和数据提供方各自上传，不互通 |
| SQL 查询 | SELECT 聚合语句 | 经白名单验证 |
| epsilon | float64 | 单次查询消耗的隐私预算 |

### 输出

```json
{
  "results": [
    {"group_key": "18-24", "count": 152},
    {"group_key": "25-34", "count": 378},
    {"group_key": "Other",  "count": 4}
  ],
  "privacy": {
    "epsilon_consumed": 0.5,
    "epsilon_remaining": 0.5,
    "k_achieved": 4,
    "rows_suppressed": 2
  }
}
```

## 评估指标

| 指标 | 说明 | 目标 |
|------|------|------|
| 隐私预算消耗率 | daily_used / daily_limit | < 100%（防止耗尽） |
| 抑制率 | suppressed_rows / total_rows | 越低越好（说明数据量足够） |
| 噪声相对误差 | |noisy - true| / true | 随 ε 增大而减小 |
| 查询成功率 | 通过审批 + 预算充足的比例 | > 90% |

## 依赖关系

```
adortb-clean-room
└── PostgreSQL  （Room配置、审批记录、预算 - 生产需持久化）
```
