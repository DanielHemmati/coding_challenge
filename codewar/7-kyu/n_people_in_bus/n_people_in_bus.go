package main

import (
	"fmt"
	"math"
)

// https://www.codewars.com/kata/5648b12ce68d9daa6b000099/train/go

func Number(busStops [][2]int) int {
	gettingIn := 0
	gettingOut := 0

	for i := range busStops {
		gettingIn += busStops[i][0]
		gettingOut += busStops[i][1]
	}

	return int(math.Abs(float64(gettingIn - gettingOut)))
}

func BetterSol(busStops [][2]int) int {
	passengers := 0

	for _, stop := range busStops {
		passengers += stop[0] - stop[1]
	}

	return passengers
}

func main() {
	fmt.Println(Number([][2]int{{10, 0}, {3, 5}, {5, 8}}))
}
