package main

import (
	"bufio"
	"fmt"
	"os"
	"syscall"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("使い方: lostbuf [buffered|flush|direct] <ファイル>")
		os.Exit(2)
	}
	mode, path := os.Args[1], os.Args[2]
	f, err := os.Create(path)
	check(err)

	switch mode {
	case "buffered", "flush":
		w := bufio.NewWriter(f)
		for i := 1; i <= 1000; i++ {
			fmt.Fprintf(w, "log line %04d\n", i)
		}
		if mode == "flush" {
			check(w.Flush())
		}
	case "direct":
		for i := 1; i <= 1000; i++ {
			fmt.Fprintf(f, "log line %04d\n", i)
		}
	default:
		fmt.Println("不明なモード:", mode)
		os.Exit(2)
	}

	// 突然落ちたことにする。defer も Flush も実行されない
	syscall.Kill(os.Getpid(), syscall.SIGKILL)
	select {}
}

func check(err error) {
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
