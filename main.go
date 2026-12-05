package main

import "fmt"

func main() {
	fmt.Printf("I am in main function\n")

	x, y := 0, 1

	fmt.Println("fibonacci series is")
	for i := 0; i < 15; i++ {

		fmt.Print(x, " ")
		x, y = y, x+y

	}

	return
}
