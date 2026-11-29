// Package ratelimit 提供基于令牌桶算法的并发安全限流器。
package ratelimit

import (
	"sync"
	"time"
)

// Limiter 令牌桶限流器，支持平滑限流和突发流量。
type Limiter struct {
	mu     sync.Mutex
	rate   float64   // 每秒生成的令牌数
	burst  float64   // 桶的最大容量
	tokens float64   // 当前令牌数
	last   time.Time // 上次更新时间
}

// New 创建一个新的限流器。
// rate 为每秒允许的操作次数，burst 为允许的最大突发请求数。
func New(rate, burst float64) *Limiter {
	return &Limiter{
		rate:   rate,
		burst:  burst,
		tokens: burst, // 初始时桶是满的
		last:   time.Now(),
	}
}

// Allow 判断是否允许一次操作。允许则消耗一个令牌并返回 true。
func (l *Limiter) Allow() bool {
	return l.AllowN(1)
}

// AllowN 判断是否允许 n 次操作。
func (l *Limiter) AllowN(n float64) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(l.last).Seconds()

	// 根据经过的时间补充令牌
	l.tokens += elapsed * l.rate
	if l.tokens > l.burst {
		l.tokens = l.burst
	}
	l.last = now

	if l.tokens >= n {
		l.tokens -= n
		return true
	}
	return false
}

// Reserve 预留未来的 n 个令牌，返回需要等待的时间。
// 如果令牌充足，等待时间为 0。
func (l *Limiter) Reserve(n float64) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(l.last).Seconds()

	l.tokens += elapsed * l.rate
	if l.tokens > l.burst {
		l.tokens = l.burst
	}
	l.last = now

	if l.tokens >= n {
		l.tokens -= n
		return 0
	}

	// 计算需要等待的时间
	deficit := n - l.tokens
	l.tokens = 0
	return time.Duration(deficit / l.rate * float64(time.Second))
}

// SetRate 动态调整速率。
func (l *Limiter) SetRate(rate float64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.rate = rate
}

// SetBurst 动态调整突发容量。如果当前令牌数超过新容量则截断。
func (l *Limiter) SetBurst(burst float64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.burst = burst
	if l.tokens > burst {
		l.tokens = burst
	}
}

// Tokens 返回当前可用的令牌数（用于监控）。
func (l *Limiter) Tokens() float64 {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(l.last).Seconds()

	tokens := l.tokens + elapsed*l.rate
	if tokens > l.burst {
		tokens = l.burst
	}
	return tokens
}
