package main

import (
	"fmt"
	"math"
)

func main() {
	price, count := 110, 3
	subtotal := price * count

	rate := 1.1
	f := float64(subtotal) * rate
	fmt.Println("小数で計算   :", f, "→ 切り上げ", math.Ceil(f))

	total := (subtotal*110 + 99) / 100
	fmt.Println("整数で計算   :", total)
}
