package main

import (
	"flag"
	"fmt"
	"os"
)

const (
	chunkMB = 10
	limitMB = 512
)

func main() {
	mb := flag.Int("mb", 200, "確保する量（MB）")
	touch := flag.Bool("touch", true, "確保したページに書き込む")
	flag.Parse()
	if *mb < chunkMB || *mb > limitMB {
		fmt.Println("-mb は", chunkMB, "以上", limitMB, "以下にしてください")
		os.Exit(2)
	}

	page := os.Getpagesize()
	var keep [][]byte
	for total := chunkMB; total <= *mb; total += chunkMB {
		b := make([]byte, chunkMB<<20)
		if *touch {
			for i := 0; i < len(b); i += page {
				b[i] = 1
			}
		}
		keep = append(keep, b)
		fmt.Println("確保:", total, "MB")
	}
	fmt.Println("done:", len(keep)*chunkMB, "MB")
}
