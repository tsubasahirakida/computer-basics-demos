// 同じ map に、複数の goroutine から書く。
package main

import (
	"fmt"
	"sync"
)

func main() {
	m := map[int]int{}
	var wg sync.WaitGroup
	for w := range 8 {
		wg.Go(func() {
			for i := range 100_000 {
				m[i%100] = w
			}
		})
	}
	wg.Wait()
	fmt.Println("要素の数:", len(m))
}
