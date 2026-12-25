// 数え落としの直し方を3つ並べて、結果と時間を比べる。
package main

import (
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

const (
	workers = 8
	times   = 1_000_000
)

// 方法1：Mutex で、同時に足せるのを1つの goroutine だけにする
func withMutex() int {
	var mu sync.Mutex
	var wg sync.WaitGroup
	count := 0
	for range workers {
		wg.Go(func() {
			for range times {
				mu.Lock()
				count++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return count
}

// 方法2：読む・足す・書くを、分けられない1つの操作にする
func withAtomic() int {
	var count atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for range times {
				count.Add(1)
			}
		})
	}
	wg.Wait()
	return int(count.Load())
}

// 方法3：共有しない。goroutine ごとに数えて、最後に足す
func split() int {
	var wg sync.WaitGroup
	results := make([]int, workers)
	for i := range workers {
		wg.Go(func() {
			n := 0
			for range times {
				n++
			}
			results[i] = n
		})
	}
	wg.Wait()
	sum := 0
	for _, n := range results {
		sum += n
	}
	return sum
}

func measure(name string, f func() int) {
	var durations []time.Duration
	result := 0
	for range 5 {
		start := time.Now()
		result = f()
		durations = append(durations, time.Since(start))
		if result != workers*times {
			fmt.Println(name, "の結果が違う:", result)
			return
		}
	}
	slices.Sort(durations)
	ms := func(d time.Duration) float64 { return d.Seconds() * 1000 }
	fmt.Printf("%-7s 結果 %d  中央値 %6.1fms（%.1f〜%.1f）\n",
		name, result, ms(durations[2]), ms(durations[0]), ms(durations[4]))
}

func main() {
	measure("mutex", withMutex)
	measure("atomic", withAtomic)
	measure("split", split)
}
