package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"time"
)

const size = 1_000_000

func main() {
	mode := "one"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	data := bytes.Repeat([]byte("a"), size)

	f, err := os.CreateTemp("", "writes-*")
	check(err)
	defer os.Remove(f.Name())
	defer f.Close()

	start := time.Now()
	switch mode {
	case "one":
		writeEachByte(f, data)
	case "bufio":
		w := bufio.NewWriter(f)
		writeEachByte(w, data)
		check(w.Flush())
	case "all":
		_, err := f.Write(data)
		check(err)
	default:
		fmt.Println("使い方: writes [one|bufio|all]")
		return
	}
	elapsed := time.Since(start)

	info, err := f.Stat()
	check(err)
	fmt.Printf("%-5s %d バイト %v\n", mode, info.Size(), elapsed.Round(time.Microsecond))
}

// writeEachByte は data を 1 バイトずつ w に書く
func writeEachByte(w io.Writer, data []byte) {
	for i := range data {
		_, err := w.Write(data[i : i+1])
		check(err)
	}
}

func check(err error) {
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
