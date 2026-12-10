package main

import "fmt"

// https://www.codewars.com/kata/5a00e05cc374cb34d100000d/train/go

func ReverseSeq(n int) []int {
	res := make([]int, n)

	for i := range n {
		res[i] = len(res) - i
	}

	return res
}

func otherSolution(n int) []int {
	res := make([]int, 0, n)

	for i := n; i > 0; i-- {
		res = append(res, i)
	}

	return res
}

func main() {
	fmt.Println(ReverseSeq(5))
	fmt.Println(otherSolution(5))
}
