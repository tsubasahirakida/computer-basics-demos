package main

import "fmt"

func main() {
	var u uint8 = 251
	var s int8 = -5

	fmt.Printf("uint8 %4d  %08b  0x%02x\n", u, u, u)
	fmt.Printf("int8  %4d  %08b  0x%02x\n", s, uint8(s), uint8(s))

	five := uint8(5)
	inverted := ^five
	fmt.Println()
	fmt.Printf("5           %08b\n", five)
	fmt.Printf("反転        %08b\n", inverted)
	fmt.Printf("反転して +1 %08b\n", inverted+1)
	fmt.Printf("5 + 251     %d\n", five+u)

	const (
		canRead  uint8 = 0b001
		canWrite uint8 = 0b010
		canAdmin uint8 = 0b100
	)
	flags := canRead | canWrite
	fmt.Println()
	fmt.Printf("読み|書き        %03b\n", flags)
	fmt.Printf("管理あり?        %t\n", flags&canAdmin != 0)
}
