package main

import (
	"fmt"
	"math"
	"strconv"
)

// https://www.codewars.com/kata/5552101f47fc5178b1000050/train/go

func DigPow(n, p int) int {
	digits := strconv.Itoa(n)
	res := 0
	for _, ch := range digits {
		ints := int(ch - '0')
		res += int(math.Pow(float64(ints), float64(p)))
		p++
	}

	if res%n == 0 {
		return res / n
	}

	return -1
}

func main() {
	fmt.Println(DigPow(46288, 3))
}
