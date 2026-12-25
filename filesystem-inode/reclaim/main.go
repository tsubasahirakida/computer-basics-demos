// reclaim は、ファイルを消した時と閉じた時で、
// ファイルシステムの空きがどれだけ変わるかを測ります。
// 空き容量そのものは表示せず、作る前との差だけを表示します。
package main

import (
	"crypto/rand"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

func main() {
	size := flag.Int("mb", 300, "作るファイルの大きさ（MiB）")
	flag.Parse()
	if err := run(*size); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(mb int) error {
	dir, err := os.MkdirTemp("", "reclaim-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir) // 自分で作った一時ディレクトリだけを消す

	base, err := free(dir)
	if err != nil {
		return err
	}
	report := func(label string) error {
		now, err := free(dir)
		if err != nil {
			return err
		}
		fmt.Printf("%-8s %+5d MiB\n", label, (now-base)/(1<<20))
		return nil
	}

	path := filepath.Join(dir, "big.log")
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	// 乱数を書く（同じバイトの並びは、圧縮されることがあるため）。
	chunk := make([]byte, 1<<20)
	for range mb {
		rand.Read(chunk)
		if _, err := f.Write(chunk); err != nil {
			return err
		}
	}
	if err := f.Sync(); err != nil { // ストレージに書き出す（第19章）
		return err
	}
	if err := report("作った後"); err != nil {
		return err
	}

	if err := os.Remove(path); err != nil {
		return err
	}
	syscall.Sync()
	if err := report("rm の後"); err != nil {
		return err
	}

	if err := f.Close(); err != nil {
		return err
	}
	syscall.Sync()
	return report("close の後")
}

// free は、dir のあるファイルシステムで、今使える空きをバイトで返します。
func free(dir string) (int64, error) {
	var s syscall.Statfs_t
	if err := syscall.Statfs(dir, &s); err != nil {
		return 0, err
	}
	return int64(s.Bavail) * int64(s.Bsize), nil
}
