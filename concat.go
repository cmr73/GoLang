package main

import "fmt"

func main() {
	fmt.Println("Enter the first String")
	var first string
	fmt.Scan(&first)
	fmt.Println("Enter the Second String")
	var Second string
	fmt.Scan(&Second)
	fmt.Printf("The concatination is %s", first+Second)
}
