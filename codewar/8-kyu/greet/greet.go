package main

import "fmt"

func main() {
	done := make(chan struct{})

	go func() {
		fmt.Println("Work completed")
		done <- struct{}{}
	}()

	<-done

	fmt.Println("Program finished")
}
