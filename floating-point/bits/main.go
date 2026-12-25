package main

import (
	"fmt"
	"math"
)

func show(x float64) {
	b := math.Float64bits(x)
	sign := b >> 63
	exp := (b >> 52) & 0x7ff
	frac := b & (1<<52 - 1)
	fmt.Printf("%v  0x%016x\n", x, b)
	fmt.Printf("  符号 %b\n", sign)
	fmt.Printf("  指数 %011b（%d - 1023 = %d）\n", exp, exp, int(exp)-1023)
	fmt.Printf("  仮数 %052b\n", frac)
}

func main() {
	show(0.5)
	show(0.25)
	show(0.1)
}
