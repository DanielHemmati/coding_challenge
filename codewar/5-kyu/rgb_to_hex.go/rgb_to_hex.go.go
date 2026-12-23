package main

import "fmt"

func RGB(r, g, b int) string {
	// i like this more
	clamp := func(n int) int {
		return min(max(n, 0), 255)
	}
	return fmt.Sprintf("%02X%02X%02X", clamp(r), clamp(g), clamp(b))
}

// or you can do this
func getValid(x int) int {
	switch {
	case x < 0:
		return 0
	case x > 255:
		return 255
	default:
		return x
	}
}

func main() {
	fmt.Println(RGB(0, 0, 0))
	fmt.Println(RGB(1, 2, 3))
	fmt.Println(RGB(255, 255, 255))
	fmt.Println(RGB(254, 253, 252))
}
