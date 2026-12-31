package main

import "fmt"

func Sum(nums ...int) int {
	sum := 0

	for i := 0; i < len(nums); i++ {
		sum += nums[i]
	}

	return sum
}

func main11() {
	a := Sum(1, 2, 3)
	fmt.Println(a)
}
