package main

import "fmt"

func main() {
	fmt.Print("Enter number of elements:")
	var n int
	fmt.Scan(&n)
	nums := make([]int, n)
	sum := 0
	for i := 0; i < n; i++ {
		fmt.Printf("Enter %d element:", i+1)
		fmt.Scan(&nums[i])
		sum += nums[i]
	}
	avg := sum / n
	fmt.Printf("The Average of %d numbers is %d\n", n, avg)
}
