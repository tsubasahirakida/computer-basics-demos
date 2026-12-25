// ファイルを閉じずに開き続けて、fd の上限に当てる。
// 上限が大きい環境でも止まるように、1000 回で打ち切る。
package main

import (
	"fmt"
	"os"
)

func main() {
	var files []*os.File
	for range 1000 {
		f, err := os.Open("go.mod")
		if err != nil {
			fmt.Println("開けた数:", len(files))
			fmt.Println("エラー:", err)
			return
		}
		files = append(files, f)
	}
	fmt.Println("開けた数:", len(files), "（上限に当たらなかった）")
}
