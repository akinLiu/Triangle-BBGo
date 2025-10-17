package graph

import (
	"fmt"
	"time"
)

// TradingPair 表示一个交易对的元数据
type TradingPair struct {
	Symbol        string // 交易对符号，如 "BTCUSDT"
	BaseCurrency  string // 基础货币，如 "BTC"
	QuoteCurrency string // 计价货币，如 "USDT"
}

// Direction 交易方向
type Direction string

const (
	DirectionBuy  Direction = "BUY"
	DirectionSell Direction = "SELL"
)

// TradingStep 表示三角套利路径中的一个交易步骤
type TradingStep struct {
	Symbol       string    // 交易对符号
	Direction    Direction // 交易方向 BUY 或 SELL
	FromCurrency string    // 源货币
	ToCurrency   string    // 目标货币
}

// String 返回交易步骤的字符串表示
func (ts TradingStep) String() string {
	return fmt.Sprintf("%s %s (%s->%s)", ts.Direction, ts.Symbol, ts.FromCurrency, ts.ToCurrency)
}

// PathDirection 路径方向
type PathDirection string

const (
	PathDirectionForward  PathDirection = "FORWARD"  // 正向
	PathDirectionBackward PathDirection = "BACKWARD" // 反向
)

// TrianglePath 表示一条完整的三角套利路径
type TrianglePath struct {
	PathID        string          // 路径唯一标识
	StartCurrency string          // 起始货币
	Steps         []TradingStep   // 交易步骤序列(固定3步)
	Direction     PathDirection   // 路径方向
	CreatedAt     time.Time       // 创建时间
}

// String 返回路径的字符串表示
func (tp TrianglePath) String() string {
	return fmt.Sprintf("Path[%s] %s: %s -> %s -> %s -> %s", 
		tp.PathID,
		tp.Direction,
		tp.StartCurrency,
		tp.Steps[0].ToCurrency,
		tp.Steps[1].ToCurrency,
		tp.Steps[2].ToCurrency,
	)
}

// GetSymbols 返回路径中涉及的所有交易对符号
func (tp TrianglePath) GetSymbols() []string {
	symbols := make([]string, len(tp.Steps))
	for i, step := range tp.Steps {
		symbols[i] = step.Symbol
	}
	return symbols
}

// Edge 表示交易图中的一条有向边
type Edge struct {
	From      string    // 源货币
	To        string    // 目标货币
	Symbol    string    // 交易对符号
	Direction Direction // 交易方向
}

// TradingGraph 交易图结构
type TradingGraph struct {
	// 邻接表: 从某个货币出发可以到达的边集合
	AdjList map[string][]Edge
	
	// 所有节点(货币)集合
	Nodes map[string]bool
	
	// 交易对映射
	Pairs map[string]*TradingPair
}

// NewTradingGraph 创建新的交易图
func NewTradingGraph() *TradingGraph {
	return &TradingGraph{
		AdjList: make(map[string][]Edge),
		Nodes:   make(map[string]bool),
		Pairs:   make(map[string]*TradingPair),
	}
}

// AddEdge 添加一条边到图中
func (g *TradingGraph) AddEdge(edge Edge) {
	// 添加节点
	g.Nodes[edge.From] = true
	g.Nodes[edge.To] = true
	
	// 添加边到邻接表
	g.AdjList[edge.From] = append(g.AdjList[edge.From], edge)
}

// GetNeighbors 获取从指定货币出发的所有边
func (g *TradingGraph) GetNeighbors(currency string) []Edge {
	return g.AdjList[currency]
}

// HasNode 检查节点是否存在
func (g *TradingGraph) HasNode(currency string) bool {
	return g.Nodes[currency]
}

// NodeCount 返回节点数量
func (g *TradingGraph) NodeCount() int {
	return len(g.Nodes)
}

// EdgeCount 返回边数量
func (g *TradingGraph) EdgeCount() int {
	count := 0
	for _, edges := range g.AdjList {
		count += len(edges)
	}
	return count
}
