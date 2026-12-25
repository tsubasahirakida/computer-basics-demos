package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "あa😀"
	fmt.Println("バイト数        :", len(s))
	fmt.Println("コードポイント数:", utf8.RuneCountInString(s))
	fmt.Println()

	for _, r := range s {
		fmt.Printf("%c  %U  % x\n", r, r, string(r))
	}
	fmt.Println()

	cut := s[:2]
	fmt.Printf("s[:2] = %q\n", cut)
	fmt.Println("UTF-8 として正しいか:", utf8.ValidString(cut))
}
