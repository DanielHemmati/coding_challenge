package main

import (
	"fmt"
)

// https://www.codewars.com/kata/514b92a657cdc65150000006/train/go

// my solution
func Multiple3And5(number int) int {
	var res []int
	total := 0

	for i := 1; i < number; i++ {
		if i%3 == 0 || i%5 == 0 {
			res = append(res, i)
		}
	}

	for _, n := range res {
		total += n
	}

	return total
}

func whyIdidntSawThis(n int) int {
	total := 0

	for i := 1; i < n; i++ {
		if i%3 == 0 || i%5 == 0 {
			total += i
		}
	}

	return total
}

func main() {
	fmt.Println(Multiple3And5(10))
	fmt.Println(whyIdidntSawThis(10))
}
