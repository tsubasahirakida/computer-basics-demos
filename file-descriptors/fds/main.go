// ファイルを開く・閉じるたびに、fd の番号がどう割り当てられるかを表示する。
package main

import (
	"fmt"
	"os"
)

func open() *os.File {
	f, err := os.Open("go.mod")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	return f
}

func main() {
	fmt.Println("stdin, stdout, stderr:", os.Stdin.Fd(), os.Stdout.Fd(), os.Stderr.Fd())

	a := open()
	b := open()
	fmt.Println("a:", a.Fd())
	fmt.Println("b:", b.Fd())

	a.Close()
	fmt.Println("a を閉じた")

	c := open()
	fmt.Println("c:", c.Fd())

	b.Close()
	c.Close()
}
