package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	err := os.WriteFile("intro/bin/hello.txt", []byte("Hi, あ\n"), 0o644)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println("PID:", os.Getpid())
	fmt.Println("Enter で終了します")
	bufio.NewReader(os.Stdin).ReadString('\n')
}
