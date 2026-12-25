// holdopen は、一時ディレクトリに app.log を作り、開いたまま待ちます。
// 待っている間に、別のターミナルから rm や lsof を試します。
// Enter を押すと、開いたままの fd から中身を読み、閉じて、
// 自分が作った一時ディレクトリを消して終わります。
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	dir, err := os.MkdirTemp("", "holdopen-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir) // 自分で作った一時ディレクトリだけを消す

	path := filepath.Join(dir, "app.log")
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	// 100MB を書く。先頭の1行は、あとで読み戻すための目印。
	if _, err := f.WriteString("first line\n"); err != nil {
		return err
	}
	chunk := make([]byte, 1<<20) // 1MiB
	for i := range chunk {
		chunk[i] = 'a'
	}
	for range 100 {
		if _, err := f.Write(chunk); err != nil {
			return err
		}
	}

	fmt.Println("PID: ", os.Getpid())
	fmt.Println("FILE:", path)
	fmt.Println("Enter で続けます")
	bufio.NewReader(os.Stdin).ReadString('\n')

	// 名前が消えていても、fd からは読める。
	info, err := f.Stat()
	if err != nil {
		return err
	}
	buf := make([]byte, len("first line\n"))
	if _, err := f.ReadAt(buf, 0); err != nil && err != io.EOF {
		return err
	}
	fmt.Printf("fd から読んだ大きさ: %d バイト\n", info.Size())
	fmt.Printf("fd から読んだ1行目: %q\n", buf)
	return nil
}
