package main

import (
	"fmt"
	"strings"
)

// https://www.codewars.com/kata/5556282156230d0e5e000089/train/go

func DNAtoRNA(dna string) string {
	return strings.ReplaceAll(dna, "T", "U")
}

func main() {
	fmt.Println(DNAtoRNA("GCAT"))
}
