package main

import "fmt"

func main() {
	fmt.Printf("I am in main function\n")

	x, y := 0, 1

	fmt.Println("fib series is")
	for i := 0; i < 10; i++ {

		fmt.Print(x, " ")
		x, y = y, x+y

	}

	return
}
