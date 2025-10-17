package graph

import (
	"fmt"
	"regexp"
	"strings"
)

// 常见的基础货币列表,用于辅助解析
var knownBaseCurrencies = []string{
	"USDT", "USDC", "BUSD", "USD", 
	"BTC", "ETH", "BNB",
}

// symbolPattern 交易对符号的正则表达式模式
var symbolPattern = regexp.MustCompile(`^[A-Z0-9]+$`)

// ParseTradingPair 解析交易对符号,提取 base 和 quote 货币
// 例如: "BTCUSDT" -> {BaseCurrency: "BTC", QuoteCurrency: "USDT"}
func ParseTradingPair(symbol string) (*TradingPair, error) {
	// 验证符号格式
	symbol = strings.TrimSpace(strings.ToUpper(symbol))
	if symbol == "" {
		return nil, fmt.Errorf("symbol cannot be empty")
	}
	
	if !symbolPattern.MatchString(symbol) {
		return nil, fmt.Errorf("invalid symbol format: %s", symbol)
	}
	
	// 尝试匹配已知的计价货币
	for _, quote := range knownBaseCurrencies {
		if strings.HasSuffix(symbol, quote) {
			base := strings.TrimSuffix(symbol, quote)
			if base == "" {
				continue
			}
			
			return &TradingPair{
				Symbol:        symbol,
				BaseCurrency:  base,
				QuoteCurrency: quote,
			}, nil
		}
	}
	
	// 如果没有匹配,尝试其他启发式方法
	// 通常计价货币长度为3-4个字符
	if len(symbol) > 6 {
		// 尝试最后4个字符作为quote
		quote := symbol[len(symbol)-4:]
		base := symbol[:len(symbol)-4]
		if len(base) >= 2 {
			return &TradingPair{
				Symbol:        symbol,
				BaseCurrency:  base,
				QuoteCurrency: quote,
			}, nil
		}
	}
	
	if len(symbol) > 5 {
		// 尝试最后3个字符作为quote
		quote := symbol[len(symbol)-3:]
		base := symbol[:len(symbol)-3]
		if len(base) >= 2 {
			return &TradingPair{
				Symbol:        symbol,
				BaseCurrency:  base,
				QuoteCurrency: quote,
			}, nil
		}
	}
	
	return nil, fmt.Errorf("cannot parse symbol: %s", symbol)
}

// ParseTradingPairs 批量解析交易对符号
func ParseTradingPairs(symbols []string) ([]*TradingPair, error) {
	pairs := make([]*TradingPair, 0, len(symbols))
	
	for _, symbol := range symbols {
		pair, err := ParseTradingPair(symbol)
		if err != nil {
			return nil, fmt.Errorf("failed to parse symbol %s: %w", symbol, err)
		}
		pairs = append(pairs, pair)
	}
	
	return pairs, nil
}

// ValidateTradingPairs 验证交易对列表的有效性
// 检查是否存在重复、是否满足最小数量等
func ValidateTradingPairs(pairs []*TradingPair) error {
	if len(pairs) < 3 {
		return fmt.Errorf("at least 3 trading pairs required for triangle arbitrage, got %d", len(pairs))
	}
	
	// 检查重复
	symbolSet := make(map[string]bool)
	for _, pair := range pairs {
		if symbolSet[pair.Symbol] {
			return fmt.Errorf("duplicate symbol: %s", pair.Symbol)
		}
		symbolSet[pair.Symbol] = true
	}
	
	// 检查是否有足够的币种连接性
	currencySet := make(map[string]bool)
	for _, pair := range pairs {
		currencySet[pair.BaseCurrency] = true
		currencySet[pair.QuoteCurrency] = true
	}
	
	if len(currencySet) < 3 {
		return fmt.Errorf("at least 3 different currencies required, got %d", len(currencySet))
	}
	
	return nil
}
