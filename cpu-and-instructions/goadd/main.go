package main

import "fmt"

//go:noinline
func add(a, b int) int {
	return a + b
}

//go:noinline
func sum(a []int) int {
	s := 0
	for i := 0; i < len(a); i++ {
		s += a[i]
	}
	return s
}

func main() {
	fmt.Println(add(1, 2))
	fmt.Println(sum([]int{1, 2, 3}))
}
