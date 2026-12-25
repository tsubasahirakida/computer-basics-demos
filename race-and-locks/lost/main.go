// 8個の goroutine が、同じ変数を 100 万回ずつ足す。
package main

import (
	"fmt"
	"sync"
)

var count int

//go:noinline
func inc() {
	count++
}

func main() {
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 1_000_000 {
				inc()
			}
		})
	}
	wg.Wait()
	fmt.Println("結果:", count, "（正しくは 8000000）")
}
