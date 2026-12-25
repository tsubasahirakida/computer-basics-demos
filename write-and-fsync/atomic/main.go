package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
)

const size = 1 << 20 // 1 MiB

// overwrite は、同じファイルを空にしてから書き直す
func overwrite(path string, data []byte) error {
	return os.WriteFile(path, data, 0o644)
}

// replace は、別名で書き、ストレージに届けてから、名前を付け替える
func replace(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // 途中で失敗したときの後片づけ
	defer tmp.Close()

	// CreateTemp は 0600 で作るので、権限を付け直す
	if err := tmp.Chmod(0o644); err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return err
	}

	// 名前の付け替えは、ディレクトリ側の書き換え
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

func main() {
	writers := map[string]func(string, []byte) error{
		"overwrite": overwrite,
		"replace":   replace,
	}
	if len(os.Args) != 2 || writers[os.Args[1]] == nil {
		fmt.Println("使い方: atomic [overwrite|replace]")
		os.Exit(2)
	}
	write := writers[os.Args[1]]

	dir, err := os.MkdirTemp("", "atomic-*")
	check(err)
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "config")
	a := bytes.Repeat([]byte("a"), size)
	b := bytes.Repeat([]byte("b"), size)
	check(os.WriteFile(path, a, 0o644))

	done := make(chan struct{}) // 書き終わりを知らせる合図
	go func() {
		defer close(done)
		for i := range 200 {
			data := a
			if i%2 == 0 {
				data = b
			}
			check(write(path, data))
		}
	}()

	reads, broken := 0, 0
	for {
		select {
		case <-done:
			fmt.Printf("%s: 読み込み %d 回のうち、長さが 1 MiB でない読み込みは %d 回\n",
				os.Args[1], reads, broken)
			return
		default:
			got, err := os.ReadFile(path)
			check(err)
			reads++
			if len(got) != size {
				broken++
			}
		}
	}
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
