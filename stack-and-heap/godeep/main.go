package main

import "fmt"

func dive(depth, max int) byte {
	var buf [1024]byte
	buf[0] = byte(depth)
	if depth == max {
		return buf[0]
	}
	return dive(depth+1, max) + buf[0]
}

func main() {
	max := 100000
	dive(1, max)
	fmt.Println("done:", max)
}
