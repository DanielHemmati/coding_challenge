package main

import (
	"fmt"
	"slices"
)

// https://www.codewars.com/kata/585d7d5adb20cf33cb000235/train/go

// though this works, it's not performant
// base case O(n), worst case O(n logn)

func FindUniq(arr []float32) float32 {
	slices.Sort(arr)
	if arr[0] == arr[1] {
		return arr[len(arr)-1]
	}
	return arr[0]
}

// we can do better. exploit the fact that it's been promise that ALL numbers are equal except one
// base case O(1), worse case O(n)

func betterAlog(arr []float32) float32 {
	common := arr[0]

	// best possible situation
	if arr[0] != arr[1] && arr[0] != arr[2] {
		return arr[0]
	}

	for _, num := range arr[1:] {
		if num != common {
			return num
		}
	}

	return common
}

func main() {
	fmt.Println(FindUniq([]float32{1.0, 1.0, 1.0, 2.0, 1.0, 1.0}))
}
