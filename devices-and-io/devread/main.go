package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	for _, path := range os.Args[1:] {
		if err := show(path); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	}
}

// show は path の先頭 8 バイトを読んで表示する。
// 普通のファイルでもデバイスファイルでも、書き方は同じ
func show(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return err
	}
	buf := make([]byte, 8)
	if _, err := io.ReadFull(f, buf); err != nil {
		return err
	}
	fmt.Printf("%-12s %s  fd=%d  % x\n", path, info.Mode(), f.Fd(), buf)
	return nil
}
