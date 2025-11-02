package main

import (
	"fmt"
	"math"
)

func main() {
	var sum, mean, sd, n float64
	n = 10
	var nums [10]float64
	sum = 0
	for i := 0; i < 10; i++ {
		fmt.Printf("\nEnter %d element:", i+1)
		fmt.Scan(&nums[i])
		sum += nums[i]
	}
	mean = sum / n
	sd = 0
	for i := 0; i < 10; i++ {
		sd += math.Pow(nums[i]-mean, 2)
	}
	sd = math.Sqrt(sd / n)
	fmt.Printf("The Standard deviation is %f", sd)
}
