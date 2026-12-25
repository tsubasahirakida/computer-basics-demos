package main

import (
	"fmt"
	"math"
)

func main() {
	var a int8 = 127
	a++
	fmt.Println("int8    127 + 1 =", a)

	b := a
	b = -b
	fmt.Println("int8    -(-128) =", b)

	var c uint8 = 255
	c++
	fmt.Println("uint8   255 + 1 =", c)

	var d uint8 = 0
	d--
	fmt.Println("uint8     0 - 1 =", d)

	var e int32 = math.MaxInt32
	fmt.Println("int32 の上限    =", e)
	e++
	fmt.Println("上限 + 1        =", e)

	var f int64 = math.MaxInt64
	fmt.Println("int64 の上限    =", f)
	f++
	fmt.Println("上限 + 1        =", f)
}
