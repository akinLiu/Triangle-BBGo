package calculator

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/triangle-bbgo/pkg/triangle/graph"
)

func createTestPath() *graph.TrianglePath {
	return &graph.TrianglePath{
		PathID:        "USDT-BTC-ETH-USDT",
		StartCurrency: "USDT",
		Direction:     graph.PathDirectionForward,
		Steps: []graph.TradingStep{
			{Symbol: "BTCUSDT", Direction: graph.DirectionBuy, FromCurrency: "USDT", ToCurrency: "BTC"},
			{Symbol: "ETHBTC", Direction: graph.DirectionBuy, FromCurrency: "BTC", ToCurrency: "ETH"},
			{Symbol: "ETHUSDT", Direction: graph.DirectionSell, FromCurrency: "ETH", ToCurrency: "USDT"},
		},
	}
}

func createTestPrices() *PathPrices {
	prices := NewPathPrices()
	
	// BTC/USDT = 50000
	prices.SetPrice(&PriceData{
		Symbol:    "BTCUSDT",
		BidPrice:  49900,
		AskPrice:  50000,
		BidVolume: 1.0,
		AskVolume: 1.0,
		Timestamp: time.Now().UnixMilli(),
		UpdatedAt: time.Now(),
	})
	
	// ETH/BTC = 0.05
	prices.SetPrice(&PriceData{
		Symbol:    "ETHBTC",
		BidPrice:  0.049,
		AskPrice:  0.050,
		BidVolume: 20.0,
		AskVolume: 20.0,
		Timestamp: time.Now().UnixMilli(),
		UpdatedAt: time.Now(),
	})
	
	// ETH/USDT = 2500
	prices.SetPrice(&PriceData{
		Symbol:    "ETHUSDT",
		BidPrice:  2500,
		AskPrice:  2510,
		BidVolume: 10.0,
		AskVolume: 10.0,
		Timestamp: time.Now().UnixMilli(),
		UpdatedAt: time.Now(),
	})
	
	return prices
}

func TestCalculator_CalculateForwardProfit(t *testing.T) {
	calc := NewCalculator(0.001, 0.002)
	path := createTestPath()
	prices := createTestPrices()
	
	profit, err := calc.CalculateForwardProfit(path, prices)
	require.NoError(t, err)
	
	// 验证计算逻辑:
	// 1 USDT -> BTC: 1/50000 = 0.00002 BTC
	// 0.00002 BTC -> ETH: 0.00002/0.05 = 0.0004 ETH
	// 0.0004 ETH -> USDT: 0.0004 * 2500 = 1.0 USDT
	// 收益率 = 1.0 - 1.0 = 0
	
	assert.InDelta(t, 0.0, profit, 0.0001)
}

func TestCalculator_CalculateBackwardProfit(t *testing.T) {
	calc := NewCalculator(0.001, 0.002)
	path := createTestPath()
	prices := createTestPrices()
	
	profit, err := calc.CalculateBackwardProfit(path, prices)
	require.NoError(t, err)
	
	// 反向路径会有不同的收益率
	assert.NotNil(t, profit)
}

func TestCalculator_CalculateNetProfit(t *testing.T) {
	calc := NewCalculator(0.001, 0.002)
	
	// 毛收益率 0.5%
	grossProfit := 0.005
	
	// 净收益率 = 0.5% - 3*0.1% = 0.2%
	netProfit := calc.CalculateNetProfit(grossProfit)
	
	assert.InDelta(t, 0.002, netProfit, 0.0001)
}

func TestCalculator_EvaluateOpportunity(t *testing.T) {
	calc := NewCalculator(0.001, 0.002)
	path := createTestPath()
	prices := createTestPrices()
	startAmount := 1000.0
	
	opp, err := calc.EvaluateOpportunity(path, DirectionForward, prices, startAmount)
	require.NoError(t, err)
	require.NotNil(t, opp)
	
	assert.Equal(t, path, opp.Path)
	assert.Equal(t, DirectionForward, opp.Direction)
	assert.Equal(t, startAmount, opp.StartAmount)
}

func TestCalculator_FindBestOpportunity(t *testing.T) {
	calc := NewCalculator(0.001, 0.002)
	path := createTestPath()
	prices := createTestPrices()
	startAmount := 1000.0
	
	result, err := calc.FindBestOpportunity(path, prices, startAmount)
	require.NoError(t, err)
	require.NotNil(t, result)
	
	assert.NotNil(t, result.ForwardOpportunity)
	assert.NotNil(t, result.BackwardOpportunity)
	assert.NotNil(t, result.BestOpportunity)
}

func TestPriceData_IsValid(t *testing.T) {
	tests := []struct {
		name  string
		price PriceData
		valid bool
	}{
		{
			name: "valid price",
			price: PriceData{
				BidPrice: 100,
				AskPrice: 101,
			},
			valid: true,
		},
		{
			name: "zero bid",
			price: PriceData{
				BidPrice: 0,
				AskPrice: 101,
			},
			valid: false,
		},
		{
			name: "ask < bid",
			price: PriceData{
				BidPrice: 101,
				AskPrice: 100,
			},
			valid: false,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.valid, tt.price.IsValid())
		})
	}
}

func TestPriceData_IsFresh(t *testing.T) {
	// Fresh price
	fresh := &PriceData{
		UpdatedAt: time.Now(),
	}
	assert.True(t, fresh.IsFresh(100*time.Millisecond))
	
	// Stale price
	stale := &PriceData{
		UpdatedAt: time.Now().Add(-200 * time.Millisecond),
	}
	assert.False(t, stale.IsFresh(100*time.Millisecond))
}

func TestPathPrices_Operations(t *testing.T) {
	prices := NewPathPrices()
	
	// Test SetPrice and GetPrice
	price1 := &PriceData{
		Symbol:    "BTCUSDT",
		BidPrice:  50000,
		AskPrice:  50100,
		UpdatedAt: time.Now(),
	}
	
	prices.SetPrice(price1)
	retrieved := prices.GetPrice("BTCUSDT")
	assert.NotNil(t, retrieved)
	assert.Equal(t, "BTCUSDT", retrieved.Symbol)
	
	// Test HasAllPrices
	assert.True(t, prices.HasAllPrices([]string{"BTCUSDT"}))
	assert.False(t, prices.HasAllPrices([]string{"BTCUSDT", "ETHUSDT"}))
}

func TestEstimateSlippage(t *testing.T) {
	// Order within available volume
	slippage := EstimateSlippage(1.0, 10.0, 50000)
	assert.InDelta(t, 0.0001, slippage, 0.0001)
	
	// Order exceeds available volume
	slippage = EstimateSlippage(20.0, 10.0, 50000)
	assert.Greater(t, slippage, 0.0001)
	
	// Invalid data
	slippage = EstimateSlippage(1.0, 0, 50000)
	assert.Equal(t, math.MaxFloat64, slippage)
}

func TestValidatePriceConsistency(t *testing.T) {
	prices := createTestPrices()
	symbols := []string{"BTCUSDT", "ETHBTC", "ETHUSDT"}
	
	err := ValidatePriceConsistency(prices, symbols)
	assert.NoError(t, err)
	
	// Missing symbol
	err = ValidatePriceConsistency(prices, []string{"BTCUSDT", "MISSING"})
	assert.Error(t, err)
}
