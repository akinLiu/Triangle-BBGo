# 三角套利策略实现指南

本文档详细说明了三角套利策略的实现细节和后续开发指导。

## 已完成的模块

### 1. 图构建模块 (pkg/triangle/graph)

**功能**:
- ✅ 交易对解析: 将符号(如"BTCUSDT")解析为base和quote货币
- ✅ 交易图构建: 使用邻接表表示货币之间的交易关系
- ✅ 三角路径发现: DFS算法搜索所有三角套利路径
- ✅ 反向路径生成: 从正向路径自动生成反向路径

**核心文件**:
- `types.go`: 数据结构定义
- `parser.go`: 交易对解析逻辑
- `builder.go`: 图构建和路径发现算法
- `graph_test.go`: 单元测试(覆盖率75.4%)

**关键算法**:
```go
// 三角路径发现 - DFS搜索
func (f *PathFinder) FindTrianglePaths(startCurrency string) ([]*TrianglePath, error)

// 生成反向路径
func GenerateReversePath(forwardPath *TrianglePath) *TrianglePath
```

### 2. 套利计算模块 (pkg/triangle/calculator)

**功能**:
- ✅ 正向/反向收益率计算
- ✅ 手续费扣除
- ✅ 套利机会评估
- ✅ 滑点估算
- ✅ 价格数据一致性验证

**核心文件**:
- `types.go`: 价格数据和套利机会结构
- `calculator.go`: 收益率计算逻辑
- `calculator_test.go`: 单元测试(覆盖率84.7%)

**关键公式**:
```
正向收益率 = (1 / Price_AB) × Price_BC × Price_CA - 1
净收益率 = 毛收益率 - 3 × 手续费率
```

### 3. 策略主控模块 (pkg/triangle)

**功能**:
- ✅ BBGO Strategy接口实现
- ✅ 配置参数验证
- ✅ 路径发现与订阅
- ✅ OrderBook更新处理
- ✅ 套利机会检测
- ✅ 定期路径重扫描

**核心文件**:
- `strategy.go`: 策略主逻辑

**工作流程**:
1. 初始化: 构建交易图 → 发现三角路径
2. 订阅: 订阅所有交易对的OrderBook
3. 监控: 处理价格更新 → 计算收益率 → 发现套利机会
4. 执行: (待实现) 执行三笔订单

## 待完成的模块

### 1. 订单执行模块 (executor)

**需要实现的功能**:

```go
// pkg/triangle/executor/types.go
type OrderRecord struct {
    OrderID         string
    Symbol          string
    Side            string  // BUY or SELL
    Quantity        float64
    FilledQuantity  float64
    AveragePrice    float64
    Fee             float64
    Status          string
}

type TradeResult struct {
    TradeID            string
    PathID             string
    Direction          string
    StartAmount        float64
    EndAmount          float64
    ActualProfitRate   float64
    Orders             []OrderRecord
    Status             string  // SUCCESS, FAILED, PARTIAL
    ExecutionTime      time.Duration
}

// pkg/triangle/executor/executor.go
type Executor struct {
    session *bbgo.ExchangeSession
    timeout time.Duration
}

// 执行三笔订单
func (e *Executor) ExecuteArbitrage(
    opportunity *calculator.ArbitrageOpportunity,
) (*TradeResult, error) {
    // 1. 计算第一笔订单数量
    // 2. 提交第一笔市价单
    // 3. 等待成交,获取实际成交量
    // 4. 根据实际成交计算第二笔数量
    // 5. 提交第二笔订单
    // 6. 提交第三笔订单
    // 7. 处理异常情况(部分成交、失败等)
    // 8. 返回执行结果
}
```

**实现要点**:
- 使用BBGO的OrderExecutor提交订单
- 处理部分成交情况
- 实现超时控制
- 记录详细的执行日志

### 2. 风险控制模块 (risk)

**需要实现的功能**:

```go
// pkg/triangle/risk/types.go
type RiskCheckResult struct {
    Passed      bool
    FailReason  string
    Warnings    []string
}

type RiskLimits struct {
    MaxAmountPerTrade float64
    MaxDailyTrades    int
    MaxPositionPerCurrency float64
    MaxSlippage       float64
}

// pkg/triangle/risk/checker.go
type Checker struct {
    limits  RiskLimits
    session *bbgo.ExchangeSession
}

// 检查余额是否充足
func (c *Checker) CheckBalance(currency string, required float64) (*RiskCheckResult, error)

// 评估滑点
func (c *Checker) CheckSlippage(opportunity *calculator.ArbitrageOpportunity) (*RiskCheckResult, error)

// 检查交易限额
func (c *Checker) CheckLimits(amount float64) (*RiskCheckResult, error)

// 综合风险检查
func (c *Checker) PerformRiskCheck(opportunity *calculator.ArbitrageOpportunity) (*RiskCheckResult, error)
```

**实现要点**:
- 查询账户余额API
- 根据OrderBook深度估算滑点
- 维护每日交易次数计数器
- 支持配置多层限额

### 3. 数据存储模块 (storage)

**需要实现的功能**:

```go
// pkg/triangle/storage/types.go
type TradeRecord struct {
    TradeID            string
    PathID             string
    Direction          string
    StartTime          time.Time
    EndTime            time.Time
    ExpectedProfitRate float64
    ActualProfitRate   float64
    StartAmount        float64
    EndAmount          float64
    ProfitUSDT         float64
    Orders             []executor.OrderRecord
    Status             string
}

type Statistics struct {
    TotalTrades       int64
    SuccessfulTrades  int64
    FailedTrades      int64
    SuccessRate       float64
    TotalProfitUSDT   float64
    AverageProfitRate float64
    MaxProfitRate     float64
    MinProfitRate     float64
}

// pkg/triangle/storage/store.go
type Store interface {
    // 保存交易记录
    SaveTradeRecord(record *TradeRecord) error
    
    // 查询交易记录
    GetTradeRecords(startTime, endTime time.Time) ([]*TradeRecord, error)
    
    // 计算统计指标
    GetStatistics(startTime, endTime time.Time) (*Statistics, error)
}

// 实现内存存储
type MemoryStore struct {
    mu      sync.RWMutex
    records []*TradeRecord
}

// 实现文件存储
type FileStore struct {
    filePath string
}
```

**实现要点**:
- 提供多种存储后端(内存、文件、数据库)
- 支持查询和统计
- 考虑并发安全
- 定期持久化到磁盘

## 集成到策略主逻辑

在 `strategy.go` 中集成新模块:

```go
type Strategy struct {
    // ... 现有字段
    
    executor *executor.Executor
    risk     *risk.Checker
    store    storage.Store
}

func (s *Strategy) initialize() error {
    // ... 现有初始化代码
    
    // 初始化执行器
    s.executor = executor.NewExecutor(s.session, time.Duration(s.ExecutionTimeout)*time.Second)
    
    // 初始化风险检查器
    s.risk = risk.NewChecker(risk.RiskLimits{
        MaxAmountPerTrade:      s.MaxAmountUSDT,
        MaxDailyTrades:         100,
        MaxPositionPerCurrency: 10000,
        MaxSlippage:            0.01,
    }, s.session)
    
    // 初始化存储
    s.store = storage.NewMemoryStore()
    
    return nil
}

func (s *Strategy) executeArbitrage(opp *calculator.ArbitrageOpportunity) {
    // 1. 风险检查
    riskCheck, err := s.risk.PerformRiskCheck(opp)
    if err != nil || !riskCheck.Passed {
        log.Warnf("Risk check failed: %s", riskCheck.FailReason)
        return
    }
    
    // 2. 执行订单
    result, err := s.executor.ExecuteArbitrage(opp)
    if err != nil {
        log.Errorf("Execution failed: %v", err)
        s.stats.failedTrades++
        return
    }
    
    // 3. 更新统计
    if result.Status == "SUCCESS" {
        s.stats.successfulTrades++
        s.stats.totalProfit += result.ActualProfitRate * opp.StartAmount
    } else {
        s.stats.failedTrades++
    }
    s.stats.totalTrades++
    
    // 4. 保存记录
    record := &storage.TradeRecord{
        TradeID:            result.TradeID,
        PathID:             opp.Path.PathID,
        Direction:          string(opp.Direction),
        ExpectedProfitRate: opp.NetProfitRate,
        ActualProfitRate:   result.ActualProfitRate,
        StartAmount:        result.StartAmount,
        EndAmount:          result.EndAmount,
        Orders:             result.Orders,
        Status:             result.Status,
    }
    s.store.SaveTradeRecord(record)
}
```

## 测试策略

### 单元测试补充

为新模块编写测试:

```bash
# 执行器测试
go test ./pkg/triangle/executor/... -v -cover

# 风险控制测试
go test ./pkg/triangle/risk/... -v -cover

# 存储模块测试
go test ./pkg/triangle/storage/... -v -cover
```

### 集成测试

创建 `pkg/triangle/integration_test.go`:

```go
func TestFullArbitrageFlow(t *testing.T) {
    // 1. 模拟市场数据
    // 2. 触发套利机会
    // 3. 执行订单(使用mock)
    // 4. 验证结果
}

func TestErrorRecovery(t *testing.T) {
    // 1. 模拟第二笔订单失败
    // 2. 验证回滚逻辑
    // 3. 确认资金安全
}
```

## 性能优化建议

### 1. 减少内存分配
```go
// 使用对象池
var priceDataPool = sync.Pool{
    New: func() interface{} {
        return &calculator.PriceData{}
    },
}

// 复用对象
priceData := priceDataPool.Get().(*calculator.PriceData)
defer priceDataPool.Put(priceData)
```

### 2. 并发控制
```go
// 限制并发执行的套利数量
type Strategy struct {
    executionSem chan struct{} // 信号量
}

func (s *Strategy) initialize() error {
    s.executionSem = make(chan struct{}, 3) // 最多3个并发
}

func (s *Strategy) executeArbitrage(opp *calculator.ArbitrageOpportunity) {
    s.executionSem <- struct{}{} // 获取许可
    defer func() { <-s.executionSem }() // 释放许可
    
    // ... 执行逻辑
}
```

### 3. 缓存优化
```go
// 预计算常量
type Strategy struct {
    totalFee float64 // 预计算 3 * feeRate
}

func (s *Strategy) initialize() error {
    s.totalFee = 3 * s.FeeRate
}
```

## 监控和告警

### 日志级别
- **DEBUG**: 详细的价格数据、计算过程
- **INFO**: 套利机会发现、订单执行成功
- **WARN**: 风险检查未通过、部分成交
- **ERROR**: 订单执行失败、网络异常

### 关键指标监控
- 套利成功率
- 平均执行延迟
- 平均收益率
- 连续失败次数

### 告警触发条件
- 连续失败次数 > 5
- 单日亏损超过阈值
- WebSocket断连频繁
- Goroutine数量异常

## 部署建议

1. **测试环境验证**: 先在Binance测试网或模拟环境运行
2. **小额资金测试**: 初次运行设置小额 maxAmountUsdt
3. **逐步放宽参数**: 确认策略稳定后再增加交易金额
4. **监控日志**: 持续关注执行情况和统计数据
5. **定期回顾**: 分析交易记录,优化参数配置

## 后续优化方向

1. **机器学习**: 使用历史数据训练模型,预测最佳执行时机
2. **跨交易所套利**: 扩展到多个交易所之间的套利
3. **限价单支持**: 在流动性充足时使用限价单降低成本
4. **动态手续费**: 根据VIP等级动态调整手续费率
5. **WebSocket重连**: 增强网络异常处理和自动重连

## 参考资料

- [BBGO官方文档](https://doc.bbgo.ai/)
- [BBGO策略示例](https://github.com/c9s/bbgo/tree/main/pkg/strategy)
- [Binance API文档](https://binance-docs.github.io/apidocs/)
