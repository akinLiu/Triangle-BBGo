package triangle

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/c9s/bbgo/pkg/bbgo"
	"github.com/c9s/bbgo/pkg/types"
	"github.com/triangle-bbgo/pkg/triangle/calculator"
	"github.com/triangle-bbgo/pkg/triangle/graph"
	log "github.com/sirupsen/logrus"
)

const ID = "triangle"

// Strategy 三角套利策略
type Strategy struct {
	// 配置参数
	Symbols          []string `json:"symbols"`
	BaseCurrencies   []string `json:"baseCurrencies"`
	MinProfitRate    float64  `json:"minProfitRate"`
	MaxAmountUSDT    float64  `json:"maxAmountUsdt"`
	FeeRate          float64  `json:"feeRate"`
	OrderbookDepth   int      `json:"orderbookDepth"`
	ExecutionTimeout int      `json:"executionTimeout"` // seconds
	
	// 路径发现配置
	PathDiscovery struct {
		Enabled       bool   `json:"enabled"`
		MinPathCount  int    `json:"minPathCount"`
		MaxPathCount  int    `json:"maxPathCount"`
		ScanInterval  string `json:"scanInterval"`
	} `json:"pathDiscovery"`
	
	// 运行时状态
	mu             sync.RWMutex
	tradingGraph   *graph.TradingGraph
	trianglePaths  []*graph.TrianglePath
	calculator     *calculator.Calculator
	priceCache     map[string]*calculator.PriceData
	session        *bbgo.ExchangeSession
	
	// 统计信息
	stats struct {
		totalTrades      int64
		successfulTrades int64
		failedTrades     int64
		totalProfit      float64
	}
}

// ID 返回策略唯一标识
func (s *Strategy) ID() string {
	return ID
}

// Validate 验证配置参数
func (s *Strategy) Validate() error {
	if len(s.Symbols) < 3 {
		return fmt.Errorf("at least 3 symbols required")
	}
	
	if len(s.BaseCurrencies) == 0 {
		return fmt.Errorf("at least 1 base currency required")
	}
	
	if s.MinProfitRate <= 0 {
		return fmt.Errorf("minProfitRate must be positive")
	}
	
	if s.MaxAmountUSDT <= 0 {
		return fmt.Errorf("maxAmountUsdt must be positive")
	}
	
	if s.FeeRate < 0 {
		return fmt.Errorf("feeRate cannot be negative")
	}
	
	return nil
}

// Subscribe 订阅市场数据
func (s *Strategy) Subscribe(session *bbgo.ExchangeSession) {
	// 订阅所有交易对的 OrderBook
	for _, symbol := range s.Symbols {
		session.Subscribe(types.BookChannel, symbol, types.SubscribeOptions{
			Depth: types.Depth(s.OrderbookDepth),
		})
	}
}

// Run 运行策略
func (s *Strategy) Run(ctx context.Context, orderExecutor bbgo.OrderExecutor, session *bbgo.ExchangeSession) error {
	s.session = session
	
	// 初始化
	if err := s.initialize(); err != nil {
		return fmt.Errorf("failed to initialize: %w", err)
	}
	
	log.Infof("[Triangle] Strategy initialized with %d paths", len(s.trianglePaths))
	
	// 订阅 OrderBook 更新
	session.MarketDataStream.OnBookUpdate(func(book types.SliceOrderBook) {
		s.handleBookUpdate(book)
	})
	
	// 如果启用路径重扫描
	if s.PathDiscovery.Enabled && s.PathDiscovery.ScanInterval != "" {
		interval, err := time.ParseDuration(s.PathDiscovery.ScanInterval)
		if err == nil {
			go s.periodicRescan(ctx, interval)
		}
	}
	
	// 等待上下文取消
	<-ctx.Done()
	
	// 打印最终统计
	s.printStats()
	
	return nil
}

// initialize 初始化策略
func (s *Strategy) initialize() error {
	// 验证配置
	if err := s.Validate(); err != nil {
		return err
	}
	
	// 初始化价格缓存
	s.priceCache = make(map[string]*calculator.PriceData)
	
	// 构建交易图
	tradingGraph, err := graph.BuildTradingGraph(s.Symbols)
	if err != nil {
		return fmt.Errorf("failed to build trading graph: %w", err)
	}
	s.tradingGraph = tradingGraph
	
	// 发现三角路径
	if err := s.discoverPaths(); err != nil {
		return fmt.Errorf("failed to discover paths: %w", err)
	}
	
	// 初始化计算器
	s.calculator = calculator.NewCalculator(s.FeeRate, s.MinProfitRate)
	
	return nil
}

// discoverPaths 发现三角套利路径
func (s *Strategy) discoverPaths() error {
	finder := graph.NewPathFinder(s.tradingGraph)
	
	if s.PathDiscovery.Enabled {
		finder.SetMinPathCount(s.PathDiscovery.MinPathCount)
		finder.SetMaxPathCount(s.PathDiscovery.MaxPathCount)
	}
	
	paths, err := finder.FindAllTrianglePaths(s.BaseCurrencies)
	if err != nil {
		return err
	}
	
	s.trianglePaths = paths
	
	// 打印发现的路径
	for i, path := range paths {
		log.Infof("[Triangle] Path %d: %s", i+1, path.String())
	}
	
	return nil
}

// handleBookUpdate 处理 OrderBook 更新
func (s *Strategy) handleBookUpdate(book types.SliceOrderBook) {
	// 更新价格缓存
	s.updatePriceCache(book)
	
	// 检查所有路径的套利机会
	s.checkArbitrageOpportunities()
}

// updatePriceCache 更新价格缓存
func (s *Strategy) updatePriceCache(book types.SliceOrderBook) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	symbol := book.Symbol
	
	// 获取最优价格
	if len(book.Bids) == 0 || len(book.Asks) == 0 {
		return
	}
	
	bestBid := book.Bids[0]
	bestAsk := book.Asks[0]
	
	priceData := &calculator.PriceData{
		Symbol:    symbol,
		BidPrice:  bestBid.Price.Float64(),
		AskPrice:  bestAsk.Price.Float64(),
		BidVolume: bestBid.Volume.Float64(),
		AskVolume: bestAsk.Volume.Float64(),
		Timestamp: time.Now().UnixMilli(),
		UpdatedAt: time.Now(),
	}
	
	s.priceCache[symbol] = priceData
}

// checkArbitrageOpportunities 检查套利机会
func (s *Strategy) checkArbitrageOpportunities() {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	// 为每条路径检查套利机会
	for _, path := range s.trianglePaths {
		// 构建价格数据
		prices := calculator.NewPathPrices()
		symbols := path.GetSymbols()
		
		allPricesAvailable := true
		for _, symbol := range symbols {
			if priceData, exists := s.priceCache[symbol]; exists {
				prices.SetPrice(priceData)
			} else {
				allPricesAvailable = false
				break
			}
		}
		
		if !allPricesAvailable {
			continue
		}
		
		// 查找最佳套利机会
		result, err := s.calculator.FindBestOpportunity(path, prices, s.MaxAmountUSDT)
		if err != nil {
			continue
		}
		
		// 如果存在有效机会,执行套利
		if result.HasOpportunity {
			log.Infof("[Triangle] Arbitrage opportunity found: Path=%s, Direction=%s, NetProfit=%.4f%%",
				path.PathID,
				result.BestOpportunity.Direction,
				result.BestOpportunity.NetProfitRate*100,
			)
			
			// TODO: 执行套利交易
			// s.executeArbitrage(result.BestOpportunity)
		}
	}
}

// periodicRescan 定期重新扫描路径
func (s *Strategy) periodicRescan(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			log.Info("[Triangle] Rescanning arbitrage paths...")
			if err := s.discoverPaths(); err != nil {
				log.Errorf("[Triangle] Failed to rescan paths: %v", err)
			}
		}
	}
}

// printStats 打印统计信息
func (s *Strategy) printStats() {
	log.Infof("[Triangle] ===== Strategy Statistics =====")
	log.Infof("[Triangle] Total Trades: %d", s.stats.totalTrades)
	log.Infof("[Triangle] Successful: %d", s.stats.successfulTrades)
	log.Infof("[Triangle] Failed: %d", s.stats.failedTrades)
	log.Infof("[Triangle] Total Profit: %.2f USDT", s.stats.totalProfit)
	
	if s.stats.totalTrades > 0 {
		successRate := float64(s.stats.successfulTrades) / float64(s.stats.totalTrades) * 100
		log.Infof("[Triangle] Success Rate: %.2f%%", successRate)
	}
}
