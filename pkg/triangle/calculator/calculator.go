package calculator

import (
	"fmt"
	"math"
	"time"

	"github.com/triangle-bbgo/pkg/triangle/graph"
)

// Calculator 套利计算器
type Calculator struct {
	feeRate         float64       // 手续费率
	minProfitRate   float64       // 最小利润率阈值
	maxPriceAge     time.Duration // 价格最大允许年龄
}

// NewCalculator 创建新的计算器
func NewCalculator(feeRate, minProfitRate float64) *Calculator {
	return &Calculator{
		feeRate:       feeRate,
		minProfitRate: minProfitRate,
		maxPriceAge:   100 * time.Millisecond, // 默认100ms
	}
}

// SetMaxPriceAge 设置价格最大年龄
func (c *Calculator) SetMaxPriceAge(maxAge time.Duration) {
	c.maxPriceAge = maxAge
}

// CalculateForwardProfit 计算正向套利收益率
// 对于路径 A -> B -> C -> A:
// 收益率 = (1 / Price_AB) × Price_BC × Price_CA - 1
func (c *Calculator) CalculateForwardProfit(path *graph.TrianglePath, prices *PathPrices) (float64, error) {
	if len(path.Steps) != 3 {
		return 0, fmt.Errorf("invalid path length: %d", len(path.Steps))
	}

	// 验证价格数据完整性
	if !prices.HasAllPrices(path.GetSymbols()) {
		return 0, fmt.Errorf("missing price data")
	}

	// 验证价格新鲜度
	if !prices.AllPricesFresh(path.GetSymbols(), c.maxPriceAge) {
		return 0, fmt.Errorf("stale price data")
	}

	// 获取每一步的价格
	stepPrices := GetStepPrices(path, prices)

	// 模拟交易流程,从1单位起始货币开始
	amount := 1.0

	for i, step := range path.Steps {
		price := stepPrices[i].Price
		if price <= 0 {
			return 0, fmt.Errorf("invalid price for step %d", i)
		}

		// 根据交易方向计算
		if step.Direction == graph.DirectionBuy {
			// 买入: amount / price
			// 例如: 1 USDT 买入 BTC, price=50000, 得到 1/50000 = 0.00002 BTC
			amount = amount / price
		} else {
			// 卖出: amount * price
			// 例如: 0.00002 BTC 卖出得到 USDT, price=50000, 得到 0.00002*50000 = 1 USDT
			amount = amount * price
		}
	}

	// 计算收益率
	profitRate := amount - 1.0

	return profitRate, nil
}

// CalculateBackwardProfit 计算反向套利收益率
// 反向路径是将正向路径反转,每步方向也反转
func (c *Calculator) CalculateBackwardProfit(path *graph.TrianglePath, prices *PathPrices) (float64, error) {
	// 生成反向路径
	reversePath := graph.GenerateReversePath(path)
	
	// 使用正向计算逻辑计算反向路径
	return c.CalculateForwardProfit(reversePath, prices)
}

// CalculateNetProfit 计算净收益率(扣除手续费)
// 净收益率 = 毛收益率 - 3 × 手续费率
func (c *Calculator) CalculateNetProfit(grossProfit float64) float64 {
	// 三笔交易,每笔扣除手续费
	totalFee := 3 * c.feeRate
	netProfit := grossProfit - totalFee
	return netProfit
}

// CalculateExpectedReturn 计算预期收益金额
func (c *Calculator) CalculateExpectedReturn(startAmount, netProfitRate float64) float64 {
	return startAmount * netProfitRate
}

// CalculateEstimatedEndAmount 计算预计结束金额
func (c *Calculator) CalculateEstimatedEndAmount(startAmount, netProfitRate float64) float64 {
	return startAmount * (1 + netProfitRate)
}

// EvaluateOpportunity 评估套利机会
func (c *Calculator) EvaluateOpportunity(
	path *graph.TrianglePath,
	direction ArbitrageDirection,
	prices *PathPrices,
	startAmount float64,
) (*ArbitrageOpportunity, error) {
	
	var grossProfit float64
	var err error
	
	// 根据方向计算毛收益率
	if direction == DirectionForward {
		grossProfit, err = c.CalculateForwardProfit(path, prices)
	} else {
		grossProfit, err = c.CalculateBackwardProfit(path, prices)
	}
	
	if err != nil {
		return nil, err
	}
	
	// 计算净收益率
	netProfit := c.CalculateNetProfit(grossProfit)
	
	// 计算预期收益和结束金额
	expectedReturn := c.CalculateExpectedReturn(startAmount, netProfit)
	estimatedEndAmount := c.CalculateEstimatedEndAmount(startAmount, netProfit)
	
	// 判断是否有效
	valid := netProfit >= c.minProfitRate
	
	opportunity := &ArbitrageOpportunity{
		Path:               path,
		Direction:          direction,
		GrossProfitRate:    grossProfit,
		NetProfitRate:      netProfit,
		ExpectedReturn:     expectedReturn,
		StartAmount:        startAmount,
		EstimatedEndAmount: estimatedEndAmount,
		Prices:             prices,
		DetectedAt:         time.Now(),
		Valid:              valid,
	}
	
	return opportunity, nil
}

// FindBestOpportunity 寻找最佳套利机会(正向或反向)
func (c *Calculator) FindBestOpportunity(
	path *graph.TrianglePath,
	prices *PathPrices,
	startAmount float64,
) (*CalculationResult, error) {
	
	// 计算正向机会
	forwardOpp, forwardErr := c.EvaluateOpportunity(path, DirectionForward, prices, startAmount)
	
	// 计算反向机会
	backwardOpp, backwardErr := c.EvaluateOpportunity(path, DirectionBackward, prices, startAmount)
	
	result := &CalculationResult{
		ForwardOpportunity:  forwardOpp,
		BackwardOpportunity: backwardOpp,
		CalculatedAt:        time.Now(),
	}
	
	// 如果两个方向都失败
	if forwardErr != nil && backwardErr != nil {
		return result, fmt.Errorf("both directions failed: forward=%v, backward=%v", forwardErr, backwardErr)
	}
	
	// 选择最佳方向
	var bestOpp *ArbitrageOpportunity
	
	if forwardErr == nil && backwardErr != nil {
		bestOpp = forwardOpp
	} else if forwardErr != nil && backwardErr == nil {
		bestOpp = backwardOpp
	} else {
		// 两个都成功,选择净收益率更高的
		if forwardOpp.NetProfitRate > backwardOpp.NetProfitRate {
			bestOpp = forwardOpp
		} else {
			bestOpp = backwardOpp
		}
	}
	
	result.BestOpportunity = bestOpp
	result.HasOpportunity = bestOpp != nil && bestOpp.IsWorthwhile(c.minProfitRate)
	
	return result, nil
}

// CalculateProfitWithSlippage 计算考虑滑点的收益率
// slippage: 滑点百分比,例如 0.001 表示 0.1% 的滑点
func (c *Calculator) CalculateProfitWithSlippage(grossProfit, slippage float64) float64 {
	// 每笔交易都有滑点影响
	// 简化模型: 总滑点 = 3 × 单笔滑点
	totalSlippage := 3 * slippage
	
	// 净收益率 = 毛收益率 - 手续费 - 滑点
	netProfit := grossProfit - (3 * c.feeRate) - totalSlippage
	
	return netProfit
}

// EstimateSlippage 根据订单量和市场深度估算滑点
func EstimateSlippage(orderAmount, availableVolume, price float64) float64 {
	if availableVolume <= 0 || price <= 0 {
		return math.MaxFloat64 // 无效数据,返回极大滑点
	}
	
	// 如果订单量小于可用量,滑点很小
	if orderAmount <= availableVolume {
		return 0.0001 // 0.01% 的基础滑点
	}
	
	// 如果订单量超过可用量,估算滑点
	// 简化模型: 滑点与订单量/可用量的比例成正比
	ratio := orderAmount / availableVolume
	estimatedSlippage := (ratio - 1.0) * 0.01 // 每超出1倍增加1%滑点
	
	return math.Min(estimatedSlippage, 0.05) // 最大5%滑点
}

// ValidatePriceConsistency 验证价格数据的一致性
func ValidatePriceConsistency(prices *PathPrices, symbols []string) error {
	if !prices.HasAllPrices(symbols) {
		return fmt.Errorf("missing price data for some symbols")
	}
	
	// 检查所有价格的有效性
	for _, symbol := range symbols {
		price := prices.GetPrice(symbol)
		if !price.IsValid() {
			return fmt.Errorf("invalid price data for %s", symbol)
		}
	}
	
	// 检查价格时间戳差异
	var minTs, maxTs int64 = math.MaxInt64, 0
	for _, symbol := range symbols {
		price := prices.GetPrice(symbol)
		if price.Timestamp < minTs {
			minTs = price.Timestamp
		}
		if price.Timestamp > maxTs {
			maxTs = price.Timestamp
		}
	}
	
	// 如果时间差超过100ms,认为不一致
	timeDiff := maxTs - minTs
	if timeDiff > 100 {
		return fmt.Errorf("price timestamps differ by %dms", timeDiff)
	}
	
	return nil
}
