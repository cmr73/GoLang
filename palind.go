package main

import "fmt"

func checkpalind(str string) bool {
	n := len(str)
	for i := 0; i < n/2; i++ {
		if str[i] != str[n-i-1] {
			return false
		}
	}
	return true
}
func main() {
	fmt.Println("Enter the String:")
	var str string
	fmt.Scan(&str)
	if checkpalind(str) {
		fmt.Println("The String is a palindrome")
	} else {
		fmt.Println("The Strinf is not a palindrome")
	}
}
