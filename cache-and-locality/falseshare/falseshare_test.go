package falseshare

import (
	"sync"
	"sync/atomic"
	"testing"
)

const perGoroutine = 1_000_000

// 2つのカウンタが隣り合っていて、同じキャッシュラインに入りやすい。
type adjacent struct {
	a atomic.Int64
	b atomic.Int64
}

// 間に 128 バイトのすき間を空けて、別のキャッシュラインに分ける。
type padded struct {
	a atomic.Int64
	_ [128]byte
	b atomic.Int64
}

// 2つの goroutine が、それぞれ自分のカウンタだけを増やす。
func run(a, b *atomic.Int64) {
	var wg sync.WaitGroup
	for _, c := range []*atomic.Int64{a, b} {
		wg.Go(func() {
			for range perGoroutine {
				c.Add(1)
			}
		})
	}
	wg.Wait()
}

func BenchmarkAdjacent(b *testing.B) {
	var c adjacent
	for b.Loop() {
		run(&c.a, &c.b)
	}
}

func BenchmarkPadded(b *testing.B) {
	var c padded
	for b.Loop() {
		run(&c.a, &c.b)
	}
}
