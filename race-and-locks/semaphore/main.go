// 10個の仕事を、同時に3個までにして動かす。
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	sem := make(chan struct{}, 3)
	var running, peak atomic.Int64
	var wg sync.WaitGroup

	for range 10 {
		wg.Go(func() {
			sem <- struct{}{}        // P 操作：空きがなければ待つ
			defer func() { <-sem }() // V 操作：終わったら返す

			n := running.Add(1)
			for {
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			time.Sleep(100 * time.Millisecond)
			running.Add(-1)
		})
	}
	wg.Wait()
	fmt.Println("同時に動いた最大の数:", peak.Load())
}
