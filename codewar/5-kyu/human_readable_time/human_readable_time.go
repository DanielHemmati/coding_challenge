package main

import "fmt"

func HumanReadableTime(seconds int) string {
	hours := seconds / 3600
	// imagine we have 125 seconds, how many minute is in 125 second
	// 2 * 60 and 5 second. you can get that 5 second using reminader
	minute := (seconds / 60) % 60
	second := seconds % 60

	return fmt.Sprintf("%02d:%02d:%02d", hours, minute, second)
}

func main() {
	fmt.Println(HumanReadableTime(60))
}
