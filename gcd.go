package main

import "fmt"

func gcd(a int, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func lcm(a int, b int) int {
	return (a * b) / gcd(a, b)
}

func main() {
	var a, b int
	fmt.Print("Enter two numbers:")
	fmt.Scanln(&a, &b)
	lcmr := lcm(a, b)
	gcdr := gcd(a, b)
	fmt.Printf("The gcd of %d and %d is %d\n", a, b, gcdr)
	fmt.Printf("The lcm of %d and %d is %d", a, b, lcmr)
}
