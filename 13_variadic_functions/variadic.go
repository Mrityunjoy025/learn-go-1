package main

import "fmt"

func sum(nums ...int) int {
	total := 0

	for _, num := range nums {
		total = total + num
	}

	return total
}

func main() {
	nums := []int{1, 2, 3, 5}
	fn := sum(nums...)
	fmt.Println(fn)
}
