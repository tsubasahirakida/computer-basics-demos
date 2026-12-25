package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)

	fmt.Println("PID:", os.Getpid(), "で待っています")

	select {
	case sig := <-ch:
		fmt.Println("受け取った:", sig)
		fmt.Println("後始末をしています")
		time.Sleep(time.Second)
		fmt.Println("終わります")
	case <-time.After(60 * time.Second):
		fmt.Println("何も届かないので終わります")
	}
}
