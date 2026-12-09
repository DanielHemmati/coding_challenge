package main

import (
	"fmt"
	"strings"
)

// https://www.codewars.com/kata/5259b20d6021e9e14c0010d4/train/go

func reverseSingleWord(word string) string {
	runes := []rune(word)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func ReverseWords(str string) string {
	words := strings.Split(str, " ")
	for i, word := range words {
		words[i] = reverseSingleWord(word)
	}
	return strings.Join(words, " ")
}

// i don't like this
func badSol(str string) (result string) {
	for _, v := range str {
		result = string(v) + result
	}
	return result
}

func main() {
	fmt.Println(ReverseWords("daniel hemmati"))
}
