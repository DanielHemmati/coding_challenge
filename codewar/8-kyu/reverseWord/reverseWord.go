package main

import (
	"fmt"
	"slices"
	"strings"
)

// https://www.codewars.com/kata/5259b20d6021e9e14c0010d4/train/go

func ReverseWords(str string) string {
	words := strings.Split(str, " ")

	for i, word := range words {
		r := []rune(word)
		slices.Reverse(r)
		words[i] = string(r)
	}

	res := strings.Join(words, " ")

	return res
}

func main() {
	fmt.Println(ReverseWords("daniel hemmati"))
}
