package main

import "fmt"

func main() {
	a, b := 0.1, 0.2
	c := 0.3
	fmt.Println("0.1 + 0.2        =", a+b)
	fmt.Println("0.3 と等しいか   =", a+b == c)
	fmt.Println()
	fmt.Printf("0.1       %.20f\n", a)
	fmt.Printf("0.2       %.20f\n", b)
	fmt.Printf("0.1 + 0.2 %.20f\n", a+b)
	fmt.Printf("0.3       %.20f\n", c)

	total := 0.0
	for range 10 {
		total += a
	}
	fmt.Println()
	fmt.Println("0.1 を10回足す   =", total)
	fmt.Println("1.0 と等しいか   =", total == 1.0)
}
