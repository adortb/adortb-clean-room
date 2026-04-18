# adortb-clean-room

九期服务。数据洁净室（Data Clean Room），提供差分隐私（Differential Privacy）和 k-匿名（k-Anonymity）两层隐私保护，允许广告主在不暴露原始用户数据的前提下进行跨数据集联合分析。

## 隐私保护算法

### 差分隐私（Differential Privacy）

使用 **Laplace 机制** 向查询结果添加校准噪声：

```
M(D) = f(D) + Laplace(0, Δf/ε)

其中：
  Δf = 查询全局敏感度（sensitivity）
       COUNT: Δf = 1
       SUM:   Δf = max_value（需由查询者声明）
  ε   = 隐私预算（epsilon），越小保护越强
```

**Laplace 分布采样**（逆CDF法）：
```
U ~ Uniform(-0.5, 0.5)
noise = -scale · sign(U) · ln(1 - 2|U|)
scale = Δf / ε
```

提供三种噪声注入函数：
- `NoisyCount(count, ε)` — COUNT 查询（Δf=1，结果取整且≥0）
- `NoisySum(sum, sensitivity, ε)` — SUM 查询
- `NoisyAvg(avg, sensitivity, ε)` — AVG 查询

### 隐私预算管理

每个 Clean Room 每日有独立的 ε 预算（Daily Epsilon Budget），防止通过多次查询积累隐私泄露：

```
每次查询消耗 ε_query
∑ ε_query ≤ ε_daily     （每天重置）
```

`BudgetManager` 线程安全（`sync.RWMutex`），支持：
- `Init(roomID, dailyEpsilon)` — 初始化日预算
- `Check(roomID, required)` — 检查预算是否充足
- `Consume(roomID, epsilon)` — 原子扣减

### k-匿名（k-Anonymity）

确保查询结果中每个分组至少包含 k 个记录，防止个体识别：

```
对所有分组 g：count(g) ≥ k

处理策略：
  count(g) ≥ k → 正常返回
  count(g) < k → 合并到 "Other" 组
  全部组 count < k → 拒绝整个查询
```

默认 k=5，可按 Room 配置。

### SQL 沙箱

`sql_sandbox.go` 限制可执行的 SQL 范围，仅允许聚合查询（SELECT + GROUP BY + COUNT/SUM/AVG），禁止：
- 无 WHERE 的全表扫描
- JOIN 泄露连接键
- 子查询 / UNION（需验证器单独控制）

## 快速开始

```bash
go build -o bin/clean-room ./cmd/clean-room
./bin/clean-room -port 8085

# 创建 Clean Room
curl -X POST http://localhost:8085/v1/rooms \
  -d '{"name":"Q2 Campaign Analysis","daily_epsilon":1.0,"k":5}'

# 执行隐私查询
curl -X POST http://localhost:8085/v1/rooms/123/query \
  -d '{"sql":"SELECT age_group, COUNT(*) FROM users GROUP BY age_group","epsilon":0.1}'
```

## API 端点

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/v1/rooms` | 创建 Clean Room |
| GET  | `/v1/rooms/:id` | 查询 Room 状态 |
| POST | `/v1/rooms/:id/datasets` | 上传数据集 |
| POST | `/v1/rooms/:id/query` | 执行隐私查询 |
| GET  | `/v1/rooms/:id/budget` | 剩余隐私预算 |
| POST | `/v1/rooms/:id/approve` | 审批查询申请 |

## 隐私保护效果

| 参数 | 效果 |
|------|------|
| ε = 0.1 | 强保护，噪声较大 |
| ε = 1.0 | 均衡（推荐默认） |
| ε = 10.0 | 弱保护，结果接近真实值 |
| k = 5 | 每组至少5个用户 |
| k = 50 | 更强匿名，适合敏感数据 |

## 技术栈

- **语言**: Go
- **数据库**: PostgreSQL（Room配置、审批工作流）
- **隐私**: 纯 Go 实现（Laplace机制 + k-匿名）

## 目录结构

```
adortb-clean-room/
├── cmd/clean-room/
├── internal/
│   ├── api/              # HTTP handler
│   ├── dataset/          # 数据集加载 + Schema 验证
│   ├── executor/         # SQL 查询执行
│   ├── privacy/
│   │   ├── differential.go  # Laplace 噪声机制
│   │   ├── k_anonymity.go   # k-匿名过滤器
│   │   ├── budget.go        # 每日 ε 预算管理
│   │   └── errors.go        # 隐私违规错误类型
│   ├── query/
│   │   ├── sql_sandbox.go   # SQL 沙箱（白名单限制）
│   │   └── validator.go     # 查询合规性校验
│   └── room/
│       ├── room.go          # Clean Room 核心逻辑
│       └── approval.go      # 查询审批工作流
└── migrations/
```
