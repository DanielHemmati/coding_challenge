package main

import (
	"fmt"
)

// https://www.codewars.com/kata/5672a98bdbdd995fad00000f/train/go

func Rps(p1, p2 string) string {
	if p1 == p2 {
		return "Draw!"
	}

	if p1 == "scissors" && p2 == "paper" {
		return "Player 1 won!"
	}

	if p1 == "paper" && p2 == "rock" {
		return "Player 1 won!"
	}

	if p1 == "rock" && p2 == "scissors" {
		return "Player 1 won!"
	}

	return "Player 2 won!"
}

func betterSol(p1, p2 string) string {
	m := map[string]string{"rock": "paper", "paper": "scissors", "scissors": "rock"}

	if p1 == p2 {
		return "Draw!"
	}

	if m[p1] == p2 {
		return "Player 2 won!"
	}

	return "Player 1 won!"
}

func main() {
	fmt.Println(Rps("rock", "paper"))
	fmt.Println(betterSol("rock", "paper"))
}
