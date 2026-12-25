package main

import (
	"fmt"
	"math"
)

func main() {
	big := 1e16
	one := 1.0
	fmt.Println("情報落ち")
	fmt.Println("  1e16 + 1 == 1e16  :", big+one == big)

	x := big
	for range 1000 {
		x += one
	}
	small := 0.0
	for range 1000 {
		small += one
	}
	fmt.Printf("  大きい数に1を1000回足す : %.0f\n", x)
	fmt.Printf("  1を1000回足してから足す : %.0f\n", big+small)

	fmt.Println("桁落ち")
	p := 1.0000001
	d := p - one
	want := 1e-7
	fmt.Println("  1.0000001 - 1     :", d)
	fmt.Printf("  1e-7 との相対誤差  : %.1e\n", math.Abs(d-want)/want)

	fmt.Println("float32")
	f := float32(16777216)
	fmt.Printf("  16777216 + 1      : %.0f\n", f+1)
}
