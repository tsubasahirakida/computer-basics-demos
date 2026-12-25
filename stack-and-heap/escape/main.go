package main

import "fmt"

type point struct {
	x, y int
}

//go:noinline
func byValue() point {
	p := point{1, 2}
	return p
}

//go:noinline
func byPointer() *point {
	p := point{3, 4}
	return &p
}

func main() {
	a := byValue()
	b := byPointer()
	fmt.Println(a.x, b.x)
}
