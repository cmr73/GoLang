package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("String Operations:")
	fmt.Println(strings.ContainsAny("ramraj", "rk"))
	fmt.Println(strings.ContainsAny("ramraj", "kl"))
	fmt.Println(strings.Contains("ramraj", "ra"))
	fmt.Println(strings.Contains("ramraj", "rk"))
	fmt.Println(strings.Count("ramraj", "r"))
	fmt.Println(strings.EqualFold("ramraj", "RAMRAJ"))
	fmt.Println(strings.EqualFold("ramraj", "ram"))
}
