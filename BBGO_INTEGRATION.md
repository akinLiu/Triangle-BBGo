# BBGO 集成说明

## 关于 BBGO 依赖

由于BBGO模块在当前环境中存在校验和不匹配的问题,项目暂时没有直接包含BBGO依赖。

## 集成方法

### 方法 1: 本地安装 BBGO

```bash
# 克隆 BBGO 仓库
git clone https://github.com/c9s/bbgo.git
cd bbgo

# 编译并安装
go install ./cmd/bbgo

# 验证安装
bbgo version
```

### 方法 2: 使用 Replace 指令

在 `go.mod` 中添加:

```go
require github.com/c9s/bbgo v1.55.0

replace github.com/c9s/bbgo => /path/to/local/bbgo
```

### 方法 3: 跳过校验和验证 (不推荐)

```bash
GOPRIVATE=github.com/c9s/bbgo go get github.com/c9s/bbgo
```

## 策略文件说明

`pkg/triangle/strategy.go` 文件实现了BBGO Strategy接口,包含以下依赖:

```go
import (
    "github.com/c9s/bbgo/pkg/bbgo"
    "github.com/c9s/bbgo/pkg/types"
    "github.com/sirupsen/logrus"
)
```

## 独立模块测试

即使没有安装BBGO,以下核心模块也可以独立测试:

```bash
# 测试交易图模块
go test ./pkg/triangle/graph/... -v

# 测试套利计算模块
go test ./pkg/triangle/calculator/... -v
```

这些模块不依赖BBGO,可以完全独立运行。

## 完整集成步骤

1. **安装 BBGO**:
   ```bash
   go install github.com/c9s/bbgo/cmd/bbgo@latest
   ```

2. **配置策略**:
   ```bash
   cp config.yaml.example bbgo.yaml
   # 编辑 bbgo.yaml,配置API密钥
   ```

3. **注册策略**:
   在你的主程序中注册三角套利策略:
   ```go
   package main
   
   import (
       "github.com/c9s/bbgo/pkg/cmd/cmdutil"
       "github.com/triangle-bbgo/pkg/triangle"
   )
   
   func init() {
       bbgo.RegisterStrategy(triangle.ID, &triangle.Strategy{})
   }
   
   func main() {
       cmdutil.RunTrade()
   }
   ```

4. **运行策略**:
   ```bash
   export BINANCE_API_KEY="your-key"
   export BINANCE_API_SECRET="your-secret"
   bbgo run --config bbgo.yaml
   ```

## 故障排除

### 问题: 找不到 BBGO 模块

**解决方案**: 
```bash
go clean -modcache
go get -u github.com/c9s/bbgo
```

### 问题: 校验和不匹配

**解决方案**:
```bash
# 清理模块缓存
go clean -modcache

# 更新 go.sum
go mod tidy

# 重新下载
go mod download
```

### 问题: 版本兼容性

**解决方案**:
查看 BBGO releases 页面,选择稳定版本:
```bash
go get github.com/c9s/bbgo@v1.x.x
```

## 参考资源

- [BBGO 官方文档](https://doc.bbgo.ai/)
- [BBGO GitHub](https://github.com/c9s/bbgo)
- [BBGO 策略开发指南](https://doc.bbgo.ai/development/strategy)
