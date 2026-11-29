# ratelimit

基于令牌桶算法的 Go 并发安全限流器。

## 特性

- 令牌桶算法，支持平滑限流和突发流量
- `sync.Mutex` 保证并发安全
- 支持动态调整速率和突发容量
- 支持 `Reserve` 模式：返回需要等待的时间而非直接拒绝

## 使用

```go
import "github.com/dragon-roar/ratelimit"

func main() {
    // 每秒 100 次，最多突发 10 次
    lim := ratelimit.New(100, 10)

    if lim.Allow() {
        // 处理请求
    }

    // 预留 n 个令牌
    wait := lim.Reserve(5)
    if wait > 0 {
        time.Sleep(wait)
    }
}
```

## API

| 方法 | 说明 |
|------|------|
| `New(rate, burst)` | 创建限流器 |
| `Allow() bool` | 消耗 1 个令牌 |
| `AllowN(n) bool` | 消耗 n 个令牌 |
| `Reserve(n) time.Duration` | 预留 n 个令牌，返回等待时间 |
| `SetRate(rate)` | 动态调整速率 |
| `SetBurst(burst)` | 动态调整突发容量 |
| `Tokens() float64` | 查询当前令牌数 |
