// manysmall は、1バイトのファイルを 1000 個作り、
// 中身の長さの合計と、割り当てられた量の合計を比べます。
// 作るのは自分の一時ディレクトリの中だけで、最後に消します。
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

const n = 1000

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	dir, err := os.MkdirTemp("", "manysmall-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir) // 自分で作った一時ディレクトリだけを消す

	var size, allocated int64
	for i := range n {
		path := filepath.Join(dir, fmt.Sprintf("%04d.txt", i))
		if err := os.WriteFile(path, []byte("a"), 0o644); err != nil {
			return err
		}
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		size += info.Size()
		// Blocks は 512 バイトを1と数える。
		allocated += info.Sys().(*syscall.Stat_t).Blocks * 512
	}

	fmt.Printf("ファイル数:     %d\n", n)
	fmt.Printf("中身の長さの合計: %d バイト\n", size)
	fmt.Printf("割り当ての合計:   %d バイト\n", allocated)

	out, err := exec.Command("du", "-sh", dir).Output()
	if err != nil {
		return err
	}
	fmt.Printf("du -sh:           %s", out)
	return nil
}
