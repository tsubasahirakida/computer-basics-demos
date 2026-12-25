// 2つのロックを逆の順番で取ると、互いに待って止まる。
// 引数なし: 全部の goroutine が止まり、Go が気づいて終了する
// server:   ほかの goroutine が動いていると、Go は気づかない（3.5秒で打ち切る）
// ordered:  2つとも同じ順番でロックを取る（止まらない）
package main

import (
	"fmt"
	"os"
	"sync"
	"time"
)

var a, b sync.Mutex

func transfer(name string, first, second *sync.Mutex, wg *sync.WaitGroup) {
	defer wg.Done()

	first.Lock()
	defer first.Unlock()
	fmt.Println(name, "1つ目のロックを取った")

	time.Sleep(100 * time.Millisecond)

	second.Lock()
	defer second.Unlock()
	fmt.Println(name, "2つ目のロックを取った")
}

func main() {
	mode := ""
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go transfer("goroutine1:", &a, &b, &wg)
	if mode == "ordered" {
		go transfer("goroutine2:", &a, &b, &wg)
	} else {
		go transfer("goroutine2:", &b, &a, &wg)
	}

	if mode == "server" {
		go func() {
			for range time.Tick(time.Second) {
				fmt.Println("ほかの goroutine は動いている")
			}
		}()
		done := make(chan struct{})
		go func() {
			wg.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(3500 * time.Millisecond):
			fmt.Println("3.5秒たっても2つは終わらないので、打ち切る")
			os.Exit(1)
		}
	}

	wg.Wait()
	fmt.Println("2つとも終わった")
}
