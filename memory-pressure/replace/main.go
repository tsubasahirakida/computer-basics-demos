package main

import (
	"fmt"
	"slices"
)

const frames = 3

// run は、枠が frames 個のときのページの出入りを表示する。
// mem は「次に追い出すもの」が先頭になるように並べる。
func run(name string, refs []int, lru bool) {
	var mem []int
	faults := 0
	fmt.Println(name)
	for _, page := range refs {
		i := slices.Index(mem, page)
		result := "当たり"
		if i < 0 {
			faults++
			result = "フォールト"
			if len(mem) == frames {
				mem = mem[1:]
			}
			mem = append(mem, page)
		} else if lru {
			mem = append(slices.Delete(mem, i, i+1), page)
		}
		fmt.Println(" ", page, mem, result)
	}
	fmt.Println("  フォールト:", faults)
}

func main() {
	refs := []int{1, 2, 3, 1, 4, 1, 2}
	run("FIFO", refs, false)
	run("LRU", refs, true)
}
