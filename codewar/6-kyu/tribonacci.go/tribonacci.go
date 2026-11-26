package main

// https://www.codewars.com/kata/556deca17c58da83c00002db/train/go

import (
	"fmt"
	"slices"
)

func Tribonacci(signature [3]float64, n int) []float64 {
	if n <= 3 {
		return slices.Clone(signature[:n])
	}

	result := slices.Clone(signature[:])

	for len(result) < n {
		i := len(result)
		next := result[i-1] + result[i-2] + result[i-3]
		result = append(result, next)
	}

	return result
}

func BetterVersionAI(sig [3]float64, n int) []float64 {
	result := make([]float64, n) // b/c we already know the size
	copy(result, sig[:])         // we need the seed to do the job, edge cases are handle by copy alone

	for i := 3; i < n; i++ {
		result[i] = result[i-1] + result[i-2] + result[i-3]
	}
	return result
}

func main() {
	fmt.Println(Tribonacci([3]float64{1, 1, 1}, 10))
	fmt.Println(BetterVersionAI([3]float64{1, 1, 1}, 0))
}
