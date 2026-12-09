package main

import (
	"fmt"
	"strconv"
	"strings"
)

// https://www.codewars.com/kata/57eae65a4321032ce000002d/train/go

func FakeBin(x string) string {
	numbers := strings.Split(x, "")
	var res strings.Builder

	for _, n := range numbers {
		nToInt, err := strconv.Atoi(n)
		if err != nil {
			return ""
		}

		if nToInt < 5 {
			res.WriteString("0")
		} else {
			res.WriteString("1")
		}
	}

	return res.String()
}

// better solution memory wise
func FakeBin2(x string) string {
	var res strings.Builder
	res.Grow(len(x))

	for _, digit := range x {
		// though problem have promise that, we do check for learning
		if digit < '0' || digit > '9' {
			return ""
		}

		if digit < '5' {
			res.WriteByte('0')
		} else {
			res.WriteByte('1')
		}
	}

	return res.String()
}

func main() {
	fmt.Println(FakeBin("12356789"))
	fmt.Println(betterSol("12356789"))
}
