package main

import "fmt"

func remdup(arr []int) []int {
	enc := map[int]bool{}
	res := []int{}
	for _, v := range arr {
		if !enc[v] {
			enc[v] = true
			res = append(res, v)
		}
	}
	return res
}
func main() {
	arr := []int{1, 2, 2, 3, 4, 3, 4, 5, 5, 4, 4}
	fmt.Println("Original Array is:", arr)
	arr = remdup(arr)
	fmt.Println("Array after removing duplicates:", arr)
}
