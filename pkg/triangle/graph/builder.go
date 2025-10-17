package graph

import (
	"fmt"
	"time"
)

// Builder 交易图构建器
type Builder struct {
	pairs []*TradingPair
	graph *TradingGraph
}

// NewBuilder 创建新的图构建器
func NewBuilder(pairs []*TradingPair) *Builder {
	return &Builder{
		pairs: pairs,
		graph: NewTradingGraph(),
	}
}

// Build 构建交易图
// 将交易对转换为图结构,每个交易对产生两条有向边(买入和卖出)
func (b *Builder) Build() (*TradingGraph, error) {
	if err := ValidateTradingPairs(b.pairs); err != nil {
		return nil, fmt.Errorf("invalid trading pairs: %w", err)
	}
	
	for _, pair := range b.pairs {
		// 保存交易对映射
		b.graph.Pairs[pair.Symbol] = pair
		
		// 添加买入方向的边: QuoteCurrency -> BaseCurrency
		// 例如 BTCUSDT: USDT --(BUY)--> BTC
		buyEdge := Edge{
			From:      pair.QuoteCurrency,
			To:        pair.BaseCurrency,
			Symbol:    pair.Symbol,
			Direction: DirectionBuy,
		}
		b.graph.AddEdge(buyEdge)
		
		// 添加卖出方向的边: BaseCurrency -> QuoteCurrency
		// 例如 BTCUSDT: BTC --(SELL)--> USDT
		sellEdge := Edge{
			From:      pair.BaseCurrency,
			To:        pair.QuoteCurrency,
			Symbol:    pair.Symbol,
			Direction: DirectionSell,
		}
		b.graph.AddEdge(sellEdge)
	}
	
	return b.graph, nil
}

// BuildTradingGraph 便捷函数:从交易对符号列表构建交易图
func BuildTradingGraph(symbols []string) (*TradingGraph, error) {
	// 解析交易对
	pairs, err := ParseTradingPairs(symbols)
	if err != nil {
		return nil, err
	}
	
	// 构建图
	builder := NewBuilder(pairs)
	return builder.Build()
}

// PathFinder 路径发现器
type PathFinder struct {
	graph         *TradingGraph
	maxPathCount  int           // 最多发现的路径数
	minPathCount  int           // 最少路径数要求
}

// NewPathFinder 创建路径发现器
func NewPathFinder(graph *TradingGraph) *PathFinder {
	return &PathFinder{
		graph:        graph,
		maxPathCount: 10,  // 默认最多10条路径
		minPathCount: 1,   // 默认至少1条路径
	}
}

// SetMaxPathCount 设置最多路径数
func (f *PathFinder) SetMaxPathCount(max int) {
	f.maxPathCount = max
}

// SetMinPathCount 设置最少路径数
func (f *PathFinder) SetMinPathCount(min int) {
	f.minPathCount = min
}

// FindTrianglePaths 从指定起始货币发现所有三角套利路径
// 返回所有正向路径(反向路径可以从正向路径推导)
func (f *PathFinder) FindTrianglePaths(startCurrency string) ([]*TrianglePath, error) {
	if !f.graph.HasNode(startCurrency) {
		return nil, fmt.Errorf("start currency %s not found in graph", startCurrency)
	}
	
	paths := make([]*TrianglePath, 0)
	visited := make(map[string]bool)
	currentPath := make([]Edge, 0, 3)
	
	// DFS搜索三角路径
	f.dfs(startCurrency, startCurrency, currentPath, visited, &paths)
	
	// 检查是否满足最少路径数要求
	if len(paths) < f.minPathCount {
		return nil, fmt.Errorf("found only %d paths, require at least %d", len(paths), f.minPathCount)
	}
	
	// 限制最多路径数
	if len(paths) > f.maxPathCount {
		paths = paths[:f.maxPathCount]
	}
	
	return paths, nil
}

// dfs 深度优先搜索三角路径
func (f *PathFinder) dfs(
	current string,
	start string,
	path []Edge,
	visited map[string]bool,
	result *[]*TrianglePath,
) {
	// 如果已经找到足够的路径,停止搜索
	if len(*result) >= f.maxPathCount {
		return
	}
	
	// 如果路径长度为3
	if len(path) == 3 {
		// 检查是否回到起始货币
		if current == start {
			// 构建 TrianglePath
			trianglePath := f.buildTrianglePath(start, path)
			*result = append(*result, trianglePath)
		}
		return
	}
	
	// 如果路径长度超过3,停止
	if len(path) > 3 {
		return
	}
	
	// 遍历当前节点的所有邻居
	for _, edge := range f.graph.GetNeighbors(current) {
		// 避免重复使用同一条边
		edgeKey := fmt.Sprintf("%s-%s-%s", edge.Symbol, edge.From, edge.To)
		if visited[edgeKey] {
			continue
		}
		
		// 标记边为已访问
		visited[edgeKey] = true
		
		// 添加边到路径
		newPath := append(path, edge)
		
		// 递归搜索
		f.dfs(edge.To, start, newPath, visited, result)
		
		// 回溯
		delete(visited, edgeKey)
	}
}

// buildTrianglePath 从边序列构建 TrianglePath
func (f *PathFinder) buildTrianglePath(startCurrency string, edges []Edge) *TrianglePath {
	steps := make([]TradingStep, len(edges))
	
	for i, edge := range edges {
		steps[i] = TradingStep{
			Symbol:       edge.Symbol,
			Direction:    edge.Direction,
			FromCurrency: edge.From,
			ToCurrency:   edge.To,
		}
	}
	
	// 生成路径ID
	pathID := fmt.Sprintf("%s-%s-%s-%s", 
		startCurrency,
		steps[0].ToCurrency,
		steps[1].ToCurrency,
		steps[2].ToCurrency,
	)
	
	return &TrianglePath{
		PathID:        pathID,
		StartCurrency: startCurrency,
		Steps:         steps,
		Direction:     PathDirectionForward,
		CreatedAt:     time.Now(),
	}
}

// FindAllTrianglePaths 从多个起始货币发现所有三角路径
func (f *PathFinder) FindAllTrianglePaths(startCurrencies []string) ([]*TrianglePath, error) {
	allPaths := make([]*TrianglePath, 0)
	
	for _, currency := range startCurrencies {
		paths, err := f.FindTrianglePaths(currency)
		if err != nil {
			// 如果某个起始货币找不到路径,继续尝试其他货币
			continue
		}
		allPaths = append(allPaths, paths...)
		
		// 如果已经找到足够的路径,停止搜索
		if len(allPaths) >= f.maxPathCount {
			break
		}
	}
	
	// 限制总路径数
	if len(allPaths) > f.maxPathCount {
		allPaths = allPaths[:f.maxPathCount]
	}
	
	if len(allPaths) < f.minPathCount {
		return nil, fmt.Errorf("found only %d paths total, require at least %d", len(allPaths), f.minPathCount)
	}
	
	return allPaths, nil
}

// GenerateReversePath 从正向路径生成反向路径
func GenerateReversePath(forwardPath *TrianglePath) *TrianglePath {
	// 反向路径的步骤是正向路径的逆序,并且方向相反
	steps := make([]TradingStep, 3)
	
	for i := 0; i < 3; i++ {
		fwdStep := forwardPath.Steps[2-i] // 逆序
		
		// 反转方向
		var reverseDir Direction
		if fwdStep.Direction == DirectionBuy {
			reverseDir = DirectionSell
		} else {
			reverseDir = DirectionBuy
		}
		
		steps[i] = TradingStep{
			Symbol:       fwdStep.Symbol,
			Direction:    reverseDir,
			FromCurrency: fwdStep.ToCurrency,   // 交换源和目标
			ToCurrency:   fwdStep.FromCurrency,
		}
	}
	
	pathID := forwardPath.PathID + "-REVERSE"
	
	return &TrianglePath{
		PathID:        pathID,
		StartCurrency: forwardPath.StartCurrency,
		Steps:         steps,
		Direction:     PathDirectionBackward,
		CreatedAt:     time.Now(),
	}
}
