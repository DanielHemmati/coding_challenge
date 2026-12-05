package main

import "fmt"

// https://www.codewars.com/kata/5513795bd3fafb56c200049e/go

func countByX(x, n int) []int {
	res := make([]int, n)

	for i := range n {
		res[i] = x * (i + 1)
	}

	return res
}

func main() {
	fmt.Println(countByX(1, 5))
	fmt.Println(countByX(2, 5))
}
