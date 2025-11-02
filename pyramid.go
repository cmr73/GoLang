package main

import "fmt"

func main() {
	var n int
	fmt.Print("Enter number of levels:")
	fmt.Scan(&n)
	fmt.Println("The pyramid pattern")
	for i := 1; i <= n; i++ {
		for j := 1; j < n-i+1; j++ {
			fmt.Print(" ")
		}
		for j := 1; j <= i; j++ {
			fmt.Printf("%d", j)
		}
		for j := i - 1; j > 0; j-- {
			fmt.Printf("%d", j)
		}
		fmt.Println()
	}
}
