// ps -M でスレッドを見るためのプログラム。
// 引数の数だけ、計算し続ける goroutine を作る。20 秒で終わる。
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	n := 0
	if len(os.Args) > 1 {
		n, _ = strconv.Atoi(os.Args[1])
	}
	for range n {
		go func() {
			for {
			}
		}()
	}
	fmt.Println("PID:", os.Getpid(), "計算する goroutine:", n)
	time.Sleep(20 * time.Second)
}
