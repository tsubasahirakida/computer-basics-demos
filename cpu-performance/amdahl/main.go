// amdahl は、並列にできる割合を決めた計算を、
// 使うコア数を変えながら実行して、何倍速くなるかを表示します。
package main

import (
	"fmt"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

const (
	total  = 1_200_000_000 // 仕事全体の量（ループの回数）
	chunks = 240           // 並列の部分を分ける数
	trials = 5             // 測る回数（中央の値を使う）
)

var sink atomic.Uint64

// spin は n 回の掛け算と足し算をする。前の結果を次に使うので、順にしか進めない。
//
//go:noinline
func spin(n int) uint64 {
	x := uint64(1)
	for range n {
		x = x*6364136223846793005 + 1442695040888963407
	}
	return x
}

// run は、仕事のうち割合 p を workers 個の goroutine に分けて実行する。
func run(p float64, workers int) time.Duration {
	start := time.Now()

	// 並列にできない部分は、1つの goroutine が順に実行する
	parallel := int(float64(total) * p)
	sink.Add(spin(total - parallel))

	// 並列にできる部分は、細かく分けて、手の空いた goroutine が次を取る
	var next atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for next.Add(1) <= chunks {
				sink.Add(spin(parallel / chunks))
			}
		})
	}
	wg.Wait()
	return time.Since(start)
}

func median(p float64, cores int) time.Duration {
	runtime.GOMAXPROCS(cores)
	var ds []time.Duration
	for range trials {
		ds = append(ds, run(p, cores))
	}
	slices.Sort(ds)
	return ds[trials/2]
}

func main() {
	for _, p := range []float64{0.5, 0.9, 1.0} {
		fmt.Printf("parallel = %.0f%%\n", p*100)
		fmt.Println("cores    time  speedup  formula")
		var one time.Duration
		for _, n := range []int{1, 2, 4, 8} {
			d := median(p, n)
			if n == 1 {
				one = d
			}
			speedup := one.Seconds() / d.Seconds()
			formula := 1 / ((1 - p) + p/float64(n))
			fmt.Printf("%5d  %5dms  %6.2fx  %6.2fx\n", n, d.Milliseconds(), speedup, formula)
		}
	}
}
