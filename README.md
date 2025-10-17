# Triangle Arbitrage Strategy for BBGO

基于 BBGO 框架的加密货币三角套利策略实现。

## 项目概述

本项目实现了一个自动化的三角套利策略，能够:
- **自动发现套利路径**: 从配置的交易对自动构建交易图，发现所有可行的三角套利路径
- **双向监控**: 同时监控正向和反向套利机会，选择收益最优的方向执行
- **实时计算**: 基于实时OrderBook数据计算套利收益率
- **风险控制**: 内置多层风险控制机制
- **高性能**: 低延迟、高吞吐的设计

## 技术架构

### 模块划分

```
pkg/triangle/
├── graph/           # 交易图构建与路径发现
│   ├── types.go     # 数据结构定义
│   ├── parser.go    # 交易对解析
│   ├── builder.go   # 图构建与路径发现算法
│   └── graph_test.go
├── calculator/      # 套利计算模块
│   ├── types.go     # 价格数据结构
│   ├── calculator.go # 收益率计算
│   └── calculator_test.go
└── strategy.go      # 策略主控模块
```

### 核心算法

#### 1. 路径发现算法
- 使用深度优先搜索(DFS)发现所有三角套利路径
- 支持多个起始货币
- 自动去重和验证

#### 2. 收益率计算
**正向路径**: A → B → C → A
```
收益率 = (1 / Price_AB) × Price_BC × Price_CA - 1
净收益率 = 收益率 - 3 × 手续费率
```

**反向路径**: A → C → B → A
```
收益率 = (1 / Price_CA) × (1 / Price_BC) × Price_AB - 1
净收益率 = 收益率 - 3 × 手续费率
```

## 快速开始

### 前置要求

- Go 1.20+
- BBGO 框架
- 交易所 API Key (支持现货交易)

### 安装

```bash
# 克隆项目
git clone <repository-url>
cd Triangle-BBGo

# 安装依赖
go mod download

# 运行测试
go test ./... -cover
```

### 配置文件

创建 `bbgo.yaml` 配置文件:

```yaml
---
sessions:
  binance:
    exchange: binance
    envVarPrefix: binance
    
strategies:
- on: binance
  triangle:
    # 交易对配置
    symbols:
      - BTCUSDT
      - ETHUSDT
      - ETHBTC
      - BNBUSDT
      - BNBBTC
      - BNBETH
    
    # 起始货币
    baseCurrencies:
      - USDT
      - BTC
    
    # 路径发现配置
    pathDiscovery:
      enabled: true
      minPathCount: 1
      maxPathCount: 10
      scanInterval: 60s
    
    # 交易参数
    minProfitRate: 0.002      # 最小利润率 0.2%
    maxAmountUsdt: 1000       # 单次最大金额
    feeRate: 0.001            # 手续费率 0.1%
    orderbookDepth: 5         # OrderBook深度
    executionTimeout: 3       # 执行超时(秒)
```

### 运行策略

```bash
# 设置环境变量
export BINANCE_API_KEY="your-api-key"
export BINANCE_API_SECRET="your-api-secret"

# 运行 BBGO
bbgo run --config bbgo.yaml
```

## 配置参数说明

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `symbols` | []string | 是 | 交易对列表 |
| `baseCurrencies` | []string | 是 | 起始货币列表 |
| `minProfitRate` | float64 | 是 | 最小利润率阈值 |
| `maxAmountUsdt` | float64 | 是 | 单次最大交易金额(USDT) |
| `feeRate` | float64 | 是 | 手续费率 |
| `orderbookDepth` | int | 否 | OrderBook订阅深度(默认5) |
| `executionTimeout` | int | 否 | 执行超时时间(秒,默认3) |
| `pathDiscovery.enabled` | bool | 否 | 是否启用路径发现(默认true) |
| `pathDiscovery.minPathCount` | int | 否 | 最少路径数要求(默认1) |
| `pathDiscovery.maxPathCount` | int | 否 | 最多监控路径数(默认10) |
| `pathDiscovery.scanInterval` | string | 否 | 重新扫描间隔(如"60s") |

## 测试

### 运行单元测试

```bash
# 测试所有模块
go test ./... -v -cover

# 测试特定模块
go test ./pkg/triangle/graph/... -v -cover
go test ./pkg/triangle/calculator/... -v -cover
```

### 测试覆盖率

当前测试覆盖率:
- **graph模块**: 75.4%
- **calculator模块**: 84.7%
- **整体目标**: ≥90%

## 项目状态

### 已完成
- ✅ 交易图构建模块
- ✅ 三角路径发现算法
- ✅ 套利计算模块
- ✅ 策略主控框架
- ✅ 单元测试(graph, calculator)

### 进行中
- 🚧 订单执行模块
- 🚧 风险控制模块
- 🚧 数据存储模块
- 🚧 集成测试

### 计划中
- ⏳ 市场数据模块完善
- ⏳ 性能优化
- ⏳ 监控告警系统

## 性能特点

- **低延迟**: 优化的数据结构和算法，快速发现套利机会
- **高吞吐**: 支持并发处理多个套利路径
- **并发安全**: 使用读写锁保护共享资源
- **内存优化**: 对象复用，减少GC压力

## 注意事项

1. **风险提示**: 
   - 套利策略存在执行风险，价格可能在执行过程中变化
   - 建议先在测试网络上验证策略

2. **手续费**: 
   - 确保配置的手续费率与实际一致
   - VIP等级用户可以降低手续费率

3. **流动性**: 
   - 选择流动性充足的交易对
   - 避免在低流动性市场执行

4. **监控**: 
   - 建议配置日志输出
   - 关注策略执行统计信息

## 开发指南

### 添加新模块

```go
// 1. 在 pkg/triangle/ 下创建新模块目录
// 2. 定义模块接口和数据结构
// 3. 实现核心逻辑
// 4. 编写单元测试
// 5. 在 strategy.go 中集成
```

### 代码规范

- 遵循 Go 语言最佳实践
- 使用有意义的变量和函数名
- 添加必要的注释
- 保持函数简洁，单一职责
- 编写测试用例，覆盖率≥90%

## 贡献

欢迎提交 Issue 和 Pull Request！

## 许可证

MIT License

## 联系方式

如有问题，请提交 GitHub Issue。
