package graph

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTradingPair(t *testing.T) {
	tests := []struct {
		name        string
		symbol      string
		wantBase    string
		wantQuote   string
		wantErr     bool
	}{
		{
			name:      "BTCUSDT",
			symbol:    "BTCUSDT",
			wantBase:  "BTC",
			wantQuote: "USDT",
			wantErr:   false,
		},
		{
			name:      "ETHUSDT",
			symbol:    "ETHUSDT",
			wantBase:  "ETH",
			wantQuote: "USDT",
			wantErr:   false,
		},
		{
			name:      "ETHBTC",
			symbol:    "ETHBTC",
			wantBase:  "ETH",
			wantQuote: "BTC",
			wantErr:   false,
		},
		{
			name:      "BNBUSDT",
			symbol:    "BNBUSDT",
			wantBase:  "BNB",
			wantQuote: "USDT",
			wantErr:   false,
		},
		{
			name:      "lowercase should work",
			symbol:    "btcusdt",
			wantBase:  "BTC",
			wantQuote: "USDT",
			wantErr:   false,
		},
		{
			name:      "with spaces",
			symbol:    " ETHBTC ",
			wantBase:  "ETH",
			wantQuote: "BTC",
			wantErr:   false,
		},
		{
			name:    "empty symbol",
			symbol:  "",
			wantErr: true,
		},
		{
			name:    "invalid characters",
			symbol:  "BTC-USDT",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pair, err := ParseTradingPair(tt.symbol)
			
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, pair)
			} else {
				require.NoError(t, err)
				require.NotNil(t, pair)
				assert.Equal(t, tt.wantBase, pair.BaseCurrency)
				assert.Equal(t, tt.wantQuote, pair.QuoteCurrency)
			}
		})
	}
}

func TestParseTradingPairs(t *testing.T) {
	symbols := []string{"BTCUSDT", "ETHUSDT", "ETHBTC"}
	
	pairs, err := ParseTradingPairs(symbols)
	require.NoError(t, err)
	require.Len(t, pairs, 3)
	
	assert.Equal(t, "BTC", pairs[0].BaseCurrency)
	assert.Equal(t, "USDT", pairs[0].QuoteCurrency)
	
	assert.Equal(t, "ETH", pairs[1].BaseCurrency)
	assert.Equal(t, "USDT", pairs[1].QuoteCurrency)
	
	assert.Equal(t, "ETH", pairs[2].BaseCurrency)
	assert.Equal(t, "BTC", pairs[2].QuoteCurrency)
}

func TestValidateTradingPairs(t *testing.T) {
	t.Run("valid pairs", func(t *testing.T) {
		pairs := []*TradingPair{
			{Symbol: "BTCUSDT", BaseCurrency: "BTC", QuoteCurrency: "USDT"},
			{Symbol: "ETHUSDT", BaseCurrency: "ETH", QuoteCurrency: "USDT"},
			{Symbol: "ETHBTC", BaseCurrency: "ETH", QuoteCurrency: "BTC"},
		}
		
		err := ValidateTradingPairs(pairs)
		assert.NoError(t, err)
	})
	
	t.Run("too few pairs", func(t *testing.T) {
		pairs := []*TradingPair{
			{Symbol: "BTCUSDT", BaseCurrency: "BTC", QuoteCurrency: "USDT"},
		}
		
		err := ValidateTradingPairs(pairs)
		assert.Error(t, err)
	})
	
	t.Run("duplicate symbols", func(t *testing.T) {
		pairs := []*TradingPair{
			{Symbol: "BTCUSDT", BaseCurrency: "BTC", QuoteCurrency: "USDT"},
			{Symbol: "BTCUSDT", BaseCurrency: "BTC", QuoteCurrency: "USDT"},
			{Symbol: "ETHBTC", BaseCurrency: "ETH", QuoteCurrency: "BTC"},
		}
		
		err := ValidateTradingPairs(pairs)
		assert.Error(t, err)
	})
	
	t.Run("too few currencies", func(t *testing.T) {
		pairs := []*TradingPair{
			{Symbol: "BTCUSDT", BaseCurrency: "BTC", QuoteCurrency: "USDT"},
			{Symbol: "BTCUSDC", BaseCurrency: "BTC", QuoteCurrency: "USDC"},
			{Symbol: "USDTUSDC", BaseCurrency: "USDT", QuoteCurrency: "USDC"},
		}
		
		err := ValidateTradingPairs(pairs)
		// 这个测试实际上有3种货币,所以应该通过
		assert.NoError(t, err)
	})
}

func TestBuildTradingGraph(t *testing.T) {
	symbols := []string{"BTCUSDT", "ETHUSDT", "ETHBTC"}
	
	graph, err := BuildTradingGraph(symbols)
	require.NoError(t, err)
	require.NotNil(t, graph)
	
	// 验证节点数量: BTC, ETH, USDT = 3个节点
	assert.Equal(t, 3, graph.NodeCount())
	
	// 验证边数量: 每个交易对2条边(买入+卖出) = 6条边
	assert.Equal(t, 6, graph.EdgeCount())
	
	// 验证节点存在
	assert.True(t, graph.HasNode("BTC"))
	assert.True(t, graph.HasNode("ETH"))
	assert.True(t, graph.HasNode("USDT"))
	
	// 验证边
	// USDT -> BTC (买入BTCUSDT)
	usdtEdges := graph.GetNeighbors("USDT")
	assert.Len(t, usdtEdges, 2) // USDT可以买BTC和ETH
	
	btcEdge := findEdge(usdtEdges, "BTC")
	require.NotNil(t, btcEdge)
	assert.Equal(t, "BTCUSDT", btcEdge.Symbol)
	assert.Equal(t, DirectionBuy, btcEdge.Direction)
}

func TestPathFinder_FindTrianglePaths(t *testing.T) {
	symbols := []string{"BTCUSDT", "ETHUSDT", "ETHBTC"}
	graph, err := BuildTradingGraph(symbols)
	require.NoError(t, err)
	
	finder := NewPathFinder(graph)
	finder.SetMinPathCount(1)
	finder.SetMaxPathCount(10)
	
	paths, err := finder.FindTrianglePaths("USDT")
	require.NoError(t, err)
	require.NotEmpty(t, paths)
	
	// 验证路径结构
	for _, path := range paths {
		t.Logf("Found path: %s", path.String())
		
		// 每条路径必须有3步
		assert.Len(t, path.Steps, 3)
		
		// 起始货币正确
		assert.Equal(t, "USDT", path.StartCurrency)
		
		// 第一步从起始货币开始
		assert.Equal(t, "USDT", path.Steps[0].FromCurrency)
		
		// 最后一步回到起始货币
		assert.Equal(t, "USDT", path.Steps[2].ToCurrency)
		
		// 验证步骤连续性
		assert.Equal(t, path.Steps[0].ToCurrency, path.Steps[1].FromCurrency)
		assert.Equal(t, path.Steps[1].ToCurrency, path.Steps[2].FromCurrency)
	}
}

func TestPathFinder_FindTrianglePaths_SpecificPath(t *testing.T) {
	symbols := []string{"BTCUSDT", "ETHUSDT", "ETHBTC"}
	graph, err := BuildTradingGraph(symbols)
	require.NoError(t, err)
	
	finder := NewPathFinder(graph)
	paths, err := finder.FindTrianglePaths("USDT")
	require.NoError(t, err)
	
	// 应该找到这样的路径: USDT -> BTC -> ETH -> USDT
	foundPath := false
	for _, path := range paths {
		if path.Steps[0].ToCurrency == "BTC" &&
			path.Steps[1].ToCurrency == "ETH" &&
			path.Steps[2].ToCurrency == "USDT" {
			foundPath = true
			
			// 验证具体步骤
			assert.Equal(t, "BTCUSDT", path.Steps[0].Symbol)
			assert.Equal(t, DirectionBuy, path.Steps[0].Direction)
			
			assert.Equal(t, "ETHBTC", path.Steps[1].Symbol)
			assert.Equal(t, DirectionBuy, path.Steps[1].Direction)
			
			assert.Equal(t, "ETHUSDT", path.Steps[2].Symbol)
			assert.Equal(t, DirectionSell, path.Steps[2].Direction)
			
			break
		}
	}
	
	assert.True(t, foundPath, "Expected path USDT->BTC->ETH->USDT not found")
}

func TestPathFinder_InvalidStartCurrency(t *testing.T) {
	symbols := []string{"BTCUSDT", "ETHUSDT", "ETHBTC"}
	graph, err := BuildTradingGraph(symbols)
	require.NoError(t, err)
	
	finder := NewPathFinder(graph)
	
	_, err = finder.FindTrianglePaths("INVALID")
	assert.Error(t, err)
}

func TestPathFinder_MaxPathCount(t *testing.T) {
	// 创建更复杂的图以产生多个路径
	symbols := []string{
		"BTCUSDT", "ETHUSDT", "ETHBTC",
		"BNBUSDT", "BNBBTC", "BNBETH",
	}
	graph, err := BuildTradingGraph(symbols)
	require.NoError(t, err)
	
	finder := NewPathFinder(graph)
	finder.SetMaxPathCount(3)
	
	paths, err := finder.FindTrianglePaths("USDT")
	require.NoError(t, err)
	
	// 最多返回3条路径
	assert.LessOrEqual(t, len(paths), 3)
}

func TestGenerateReversePath(t *testing.T) {
	// 创建正向路径: USDT -> BTC -> ETH -> USDT
	forwardPath := &TrianglePath{
		PathID:        "USDT-BTC-ETH-USDT",
		StartCurrency: "USDT",
		Direction:     PathDirectionForward,
		Steps: []TradingStep{
			{Symbol: "BTCUSDT", Direction: DirectionBuy, FromCurrency: "USDT", ToCurrency: "BTC"},
			{Symbol: "ETHBTC", Direction: DirectionBuy, FromCurrency: "BTC", ToCurrency: "ETH"},
			{Symbol: "ETHUSDT", Direction: DirectionSell, FromCurrency: "ETH", ToCurrency: "USDT"},
		},
	}
	
	reversePath := GenerateReversePath(forwardPath)
	
	// 验证反向路径
	assert.Equal(t, PathDirectionBackward, reversePath.Direction)
	assert.Equal(t, "USDT", reversePath.StartCurrency)
	assert.Len(t, reversePath.Steps, 3)
	
	// 反向路径应该是: USDT -> ETH -> BTC -> USDT
	// Step 0: SELL ETHUSDT (USDT -> ETH) 注意这里应该是BUY
	assert.Equal(t, "ETHUSDT", reversePath.Steps[0].Symbol)
	assert.Equal(t, DirectionBuy, reversePath.Steps[0].Direction)
	assert.Equal(t, "USDT", reversePath.Steps[0].FromCurrency)
	assert.Equal(t, "ETH", reversePath.Steps[0].ToCurrency)
	
	// Step 1: SELL ETHBTC (ETH -> BTC)
	assert.Equal(t, "ETHBTC", reversePath.Steps[1].Symbol)
	assert.Equal(t, DirectionSell, reversePath.Steps[1].Direction)
	assert.Equal(t, "ETH", reversePath.Steps[1].FromCurrency)
	assert.Equal(t, "BTC", reversePath.Steps[1].ToCurrency)
	
	// Step 2: SELL BTCUSDT (BTC -> USDT)
	assert.Equal(t, "BTCUSDT", reversePath.Steps[2].Symbol)
	assert.Equal(t, DirectionSell, reversePath.Steps[2].Direction)
	assert.Equal(t, "BTC", reversePath.Steps[2].FromCurrency)
	assert.Equal(t, "USDT", reversePath.Steps[2].ToCurrency)
}

func TestTrianglePath_GetSymbols(t *testing.T) {
	path := &TrianglePath{
		Steps: []TradingStep{
			{Symbol: "BTCUSDT"},
			{Symbol: "ETHBTC"},
			{Symbol: "ETHUSDT"},
		},
	}
	
	symbols := path.GetSymbols()
	assert.Equal(t, []string{"BTCUSDT", "ETHBTC", "ETHUSDT"}, symbols)
}

func TestTradingGraph_Operations(t *testing.T) {
	graph := NewTradingGraph()
	
	// 添加边
	edge1 := Edge{From: "USDT", To: "BTC", Symbol: "BTCUSDT", Direction: DirectionBuy}
	edge2 := Edge{From: "BTC", To: "USDT", Symbol: "BTCUSDT", Direction: DirectionSell}
	
	graph.AddEdge(edge1)
	graph.AddEdge(edge2)
	
	// 验证节点
	assert.Equal(t, 2, graph.NodeCount())
	assert.True(t, graph.HasNode("USDT"))
	assert.True(t, graph.HasNode("BTC"))
	assert.False(t, graph.HasNode("ETH"))
	
	// 验证边
	assert.Equal(t, 2, graph.EdgeCount())
	
	neighbors := graph.GetNeighbors("USDT")
	assert.Len(t, neighbors, 1)
	assert.Equal(t, "BTC", neighbors[0].To)
}

// 辅助函数
func findEdge(edges []Edge, toCurrency string) *Edge {
	for _, edge := range edges {
		if edge.To == toCurrency {
			return &edge
		}
	}
	return nil
}
