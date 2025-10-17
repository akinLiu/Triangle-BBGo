package calculator

import (
	"time"

	"github.com/triangle-bbgo/pkg/triangle/graph"
)

// PriceData 价格数据
type PriceData struct {
	Symbol    string    // 交易对符号
	BidPrice  float64   // 买一价(能卖出的价格)
	AskPrice  float64   // 卖一价(需支付的价格)
	BidVolume float64   // 买一量
	AskVolume float64   // 卖一量
	Timestamp int64     // 时间戳(毫秒)
	UpdatedAt time.Time // 更新时间
}

// IsValid 检查价格数据是否有效
func (p *PriceData) IsValid() bool {
	return p.BidPrice > 0 && p.AskPrice > 0 && p.AskPrice >= p.BidPrice
}

// IsFresh 检查数据是否新鲜(在指定时间窗口内)
func (p *PriceData) IsFresh(maxAge time.Duration) bool {
	return time.Since(p.UpdatedAt) <= maxAge
}

// PathPrices 路径价格数据集合
type PathPrices struct {
	Prices    map[string]*PriceData // symbol -> PriceData
	UpdatedAt time.Time             // 最后更新时间
}

// NewPathPrices 创建新的路径价格集合
func NewPathPrices() *PathPrices {
	return &PathPrices{
		Prices:    make(map[string]*PriceData),
		UpdatedAt: time.Now(),
	}
}

// SetPrice 设置价格数据
func (pp *PathPrices) SetPrice(price *PriceData) {
	pp.Prices[price.Symbol] = price
	pp.UpdatedAt = time.Now()
}

// GetPrice 获取价格数据
func (pp *PathPrices) GetPrice(symbol string) *PriceData {
	return pp.Prices[symbol]
}

// HasAllPrices 检查是否包含所有需要的交易对价格
func (pp *PathPrices) HasAllPrices(symbols []string) bool {
	for _, symbol := range symbols {
		if _, exists := pp.Prices[symbol]; !exists {
			return false
		}
	}
	return true
}

// AllPricesFresh 检查所有价格是否新鲜
func (pp *PathPrices) AllPricesFresh(symbols []string, maxAge time.Duration) bool {
	for _, symbol := range symbols {
		price, exists := pp.Prices[symbol]
		if !exists || !price.IsFresh(maxAge) {
			return false
		}
	}
	return true
}

// ArbitrageDirection 套利方向
type ArbitrageDirection string

const (
	DirectionForward  ArbitrageDirection = "FORWARD"  // 正向
	DirectionBackward ArbitrageDirection = "BACKWARD" // 反向
)

// ArbitrageOpportunity 套利机会
type ArbitrageOpportunity struct {
	Path              *graph.TrianglePath  // 三角路径
	Direction         ArbitrageDirection   // 套利方向
	GrossProfitRate   float64              // 毛收益率
	NetProfitRate     float64              // 净收益率(扣除手续费)
	ExpectedReturn    float64              // 预期收益(基于起始金额)
	StartAmount       float64              // 起始金额
	EstimatedEndAmount float64             // 预计结束金额
	Prices            *PathPrices          // 使用的价格数据
	DetectedAt        time.Time            // 发现时间
	Valid             bool                 // 是否有效
}

// IsWorthwhile 判断套利机会是否值得执行
func (ao *ArbitrageOpportunity) IsWorthwhile(minProfitRate float64) bool {
	return ao.Valid && ao.NetProfitRate >= minProfitRate
}

// CalculationResult 计算结果
type CalculationResult struct {
	ForwardOpportunity  *ArbitrageOpportunity // 正向套利机会
	BackwardOpportunity *ArbitrageOpportunity // 反向套利机会
	BestOpportunity     *ArbitrageOpportunity // 最佳套利机会
	HasOpportunity      bool                  // 是否存在套利机会
	CalculatedAt        time.Time             // 计算时间
}

// StepPrice 单步价格信息
type StepPrice struct {
	Symbol    string  // 交易对符号
	Direction string  // 交易方向
	Price     float64 // 使用的价格
	Volume    float64 // 可用量
}

// GetStepPrices 获取路径中每一步的价格
func GetStepPrices(path *graph.TrianglePath, prices *PathPrices) []StepPrice {
	stepPrices := make([]StepPrice, len(path.Steps))
	
	for i, step := range path.Steps {
		priceData := prices.GetPrice(step.Symbol)
		if priceData == nil {
			continue
		}
		
		var price, volume float64
		if step.Direction == graph.DirectionBuy {
			// 买入使用卖一价
			price = priceData.AskPrice
			volume = priceData.AskVolume
		} else {
			// 卖出使用买一价
			price = priceData.BidPrice
			volume = priceData.BidVolume
		}
		
		stepPrices[i] = StepPrice{
			Symbol:    step.Symbol,
			Direction: string(step.Direction),
			Price:     price,
			Volume:    volume,
		}
	}
	
	return stepPrices
}
