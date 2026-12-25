package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const count = 1000

func main() {
	dir, err := os.MkdirTemp("", "gosync-*")
	check(err)
	defer os.RemoveAll(dir)

	run(filepath.Join(dir, "a"), "f.Sync()", func(f *os.File) error {
		return f.Sync()
	})
	run(filepath.Join(dir, "b"), "syscall.Fsync", func(f *os.File) error {
		return syscall.Fsync(int(f.Fd()))
	})
}

// run は 4KB を書くたびに flush を呼び、かかった時間を表示する
func run(path, name string, flush func(*os.File) error) {
	f, err := os.Create(path)
	check(err)
	defer f.Close()
	data := bytes.Repeat([]byte("a"), 4096)

	start := time.Now()
	for range count {
		_, err := f.Write(data)
		check(err)
		check(flush(f))
	}
	elapsed := time.Since(start)

	fmt.Printf("%-13s 合計 %8.1f ms  1回あたり %8.1f us\n", name,
		float64(elapsed.Microseconds())/1000,
		float64(elapsed.Microseconds())/count)
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
