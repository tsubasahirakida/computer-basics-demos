package main

import "fmt"

func main() {
	x := 1
	fmt.Println("1 << 10 =", x<<10)

	var big int8 = 64
	fmt.Println("int8(64) << 1 =", big<<1)

	var s int8 = -8
	var u uint8 = 248
	fmt.Println()
	fmt.Printf("int8  %4d  %08b\n", s, uint8(s))
	fmt.Printf(">> 1  %4d  %08b\n", s>>1, uint8(s>>1))
	fmt.Printf("uint8 %4d  %08b\n", u, u)
	fmt.Printf(">> 1  %4d  %08b\n", u>>1, u>>1)
}
