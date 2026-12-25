// TCP の待ち受けを開いたまま待つ。lsof で fd の一覧を見るためのもの。
package main

import (
	"fmt"
	"net"
	"os"
	"time"
)

func main() {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer l.Close()

	fmt.Println("PID:", os.Getpid(), "待ち受け:", l.Addr())
	time.Sleep(30 * time.Second)
}
