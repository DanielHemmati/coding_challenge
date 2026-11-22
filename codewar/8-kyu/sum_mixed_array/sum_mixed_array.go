package main

// https://www.codewars.com/kata/57eaeb9578748ff92a000009/train/go

import (
	"fmt"
	"strconv"
)

func sumMix(arr []any) int {
	sum := 0

	for _, value := range arr {
		if nStr, ok := value.(string); ok {
			num, err := strconv.Atoi(nStr)
			if err != nil {
				continue
			}

			sum += num
		} else {
			sum += value.(int)
		}
	}
	return sum
}

func betterVersion(arr []any) int {
	sum := 0

	for _, value := range arr {
		switch v := value.(type) {
		case int:
			sum += v

		case string:
			num, err := strconv.Atoi(v)
			if err != nil {
				continue
			}
			sum += num
		}
	}

	return sum
}

func main() {
	a := []any{9, 3, "7", "3"}
	fmt.Println(sumMix(a))
}
