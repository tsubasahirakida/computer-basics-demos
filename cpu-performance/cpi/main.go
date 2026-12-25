// cpi は、同じ回数の計算を、2通りの順番で実行します。
// /usr/bin/time -l と一緒に使い、命令の数とサイクル数を比べます。
//
//	chain       前の結果を次の計算に使う
//	independent 4つの計算が、互いの結果を使わない
package main

import (
	"fmt"
	"os"
	"time"
)

const n = 2_000_000_000 // step を呼ぶ回数

// step は、ビットをずらして混ぜてから掛け算する。
func step(x uint64) uint64 {
	return (x ^ x>>33) * 0x9e3779b97f4a7c15
}

//go:noinline
func chain() uint64 {
	a := uint64(1)
	for range n / 4 {
		a = step(a)
		a = step(a)
		a = step(a)
		a = step(a)
	}
	return a
}

//go:noinline
func independent() uint64 {
	a, b, c, d := uint64(1), uint64(2), uint64(3), uint64(4)
	for range n / 4 {
		a = step(a)
		b = step(b)
		c = step(c)
		d = step(d)
	}
	return a ^ b ^ c ^ d
}

func main() {
	funcs := map[string]func() uint64{"chain": chain, "independent": independent}
	if len(os.Args) != 2 || funcs[os.Args[1]] == nil {
		fmt.Fprintln(os.Stderr, "usage: cpi chain|independent")
		os.Exit(1)
	}
	start := time.Now()
	result := funcs[os.Args[1]]()
	fmt.Println(os.Args[1], time.Since(start).Round(time.Millisecond), "result", result%10)
}
