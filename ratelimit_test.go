package ratelimit

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestAllow(t *testing.T) {
	lim := New(100, 10)

	// 初始应能消耗所有突发令牌
	for i := 0; i < 10; i++ {
		if !lim.Allow() {
			t.Fatalf("第 %d 次请求应该被允许", i+1)
		}
	}

	// 令牌耗尽后应拒绝
	if lim.Allow() {
		t.Fatal("令牌耗尽后不应允许")
	}
}

func TestAllowN(t *testing.T) {
	lim := New(100, 10)

	// 一次消耗 5 个令牌
	if !lim.AllowN(5) {
		t.Fatal("AllowN(5) 应该返回 true")
	}

	if lim.AllowN(6) {
		t.Fatal("AllowN(6) 应该返回 false，剩余令牌不足")
	}
}

func TestRefill(t *testing.T) {
	lim := New(100, 5)

	// 耗尽令牌
	for i := 0; i < 5; i++ {
		lim.Allow()
	}

	// 应该被拒绝
	if lim.Allow() {
		t.Fatal("令牌耗尽后不应允许")
	}

	// 等待 20ms，每秒 100 个 → 应恢复约 2 个令牌
	time.Sleep(20 * time.Millisecond)

	if !lim.Allow() {
		t.Fatal("等待后令牌应已恢复")
	}
}

func TestReserve(t *testing.T) {
	lim := New(100, 10)

	// 预留 5 个令牌，应立即可用
	wait := lim.Reserve(5)
	if wait != 0 {
		t.Fatalf("Reserve(5) 等待时间应为 0，实际 %v", wait)
	}

	// 预留 100 个令牌，需要等待
	wait = lim.Reserve(100)
	if wait == 0 {
		t.Fatal("Reserve(100) 应有非零等待时间")
	}
}

func TestSetRate(t *testing.T) {
	lim := New(100, 5)

	// 耗尽令牌
	for i := 0; i < 5; i++ {
		lim.Allow()
	}

	// 降低速率到极低，等待后仍无令牌
	lim.SetRate(0.1)
	time.Sleep(10 * time.Millisecond)

	if lim.Allow() {
		t.Fatal("速率降低后不应立即获得令牌")
	}
}

func TestSetBurst(t *testing.T) {
	lim := New(100, 10)
	lim.SetBurst(3)

	// 当前令牌数应被截断到 3
	if lim.Tokens() > 3 {
		t.Fatalf("burst 降低后令牌数不应超过 3，实际 %f", lim.Tokens())
	}
}

func TestConcurrent(t *testing.T) {
	lim := New(1000, 100)
	done := make(chan bool)
	var allowed atomic.Int64

	for i := 0; i < 100; i++ {
		go func() {
			if lim.Allow() {
				allowed.Add(1)
			}
			done <- true
		}()
	}

	for i := 0; i < 100; i++ {
		<-done
	}

	if n := allowed.Load(); n > 100 {
		t.Fatalf("并发请求允许数不应超过 burst，burst=100，实际允许 %d", n)
	}
}
