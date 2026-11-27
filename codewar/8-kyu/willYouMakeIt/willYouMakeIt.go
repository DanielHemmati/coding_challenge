package main

import "fmt"

// https://www.codewars.com/kata/5861d28f124b35723e00005e/train/go

func ZeroFuel(distanceToPump int, mpg int, fuelLeft int) bool {
	return (mpg * fuelLeft) >= distanceToPump
}

func main() {
	fmt.Println(ZeroFuel(50, 25, 2))
}
