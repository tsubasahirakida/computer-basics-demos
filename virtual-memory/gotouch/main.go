package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

const size = 256 << 20

func report(label string) {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		panic(err)
	}
	fmt.Println("---", label, "---")
	fmt.Println("minflt:", ru.Minflt)
	cmd := exec.Command("ps", "-o", "pid,rss,vsz", "-p", strconv.Itoa(os.Getpid()))
	cmd.Stdout = os.Stdout
	if err := cmd.Run(); err != nil {
		panic(err)
	}
}

func main() {
	page := os.Getpagesize()
	report("start")

	b := make([]byte, size)
	report("after make")

	for i := 0; i < len(b); i += page {
		b[i] = 1
	}
	report("after touch")
}
