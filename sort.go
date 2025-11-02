package main

import (
	"fmt"
	"sort"
)

func main() {
	nums := []int{3, 435, 541, 3, 3, 23, 2, 23}
	fmt.Print("Integer Reverse Sort:")
	sort.Sort(sort.Reverse(sort.IntSlice(nums)))
	fmt.Println(nums)
	strs := []string{"aa", "av", "adf", "afs", "asd", "das"}
	fmt.Print("String Reverse Sort:")
	sort.Sort(sort.Reverse(sort.StringSlice(strs)))
	fmt.Println(strs)
}
