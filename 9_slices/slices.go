package main

import (
	"fmt"
)

//slices = dynamic
// most used construct in go
//usefull methods

func main() {
	// //uninitiazed slice is nil
	// var nums []int
	// fmt.Println(nums == nil)

	// var nums = make([]int, 2, 5)
	// //fmt.Println(nums)
	// // capacity -> maximum number of elements can fit
	// //fmt.Println(cap(nums))

	// //nums := []int{}
	// nums[0] = 3
	// // nums = append(nums, 1)
	// // nums = append(nums, 2)
	// // nums = append(nums, 3)
	// // nums = append(nums, 4)
	// fmt.Println(nums)
	// fmt.Println(cap(nums))
	// fmt.Println(len(nums))

	// var nums = make([]int, 0, 5)
	// nums = append(nums, 2)
	// var nums2 = make([]int, len(nums))

	// //copy function
	// copy(nums2, nums)
	// fmt.Println(nums, nums2)

	//Slice
	// var nums1 = []int{1, 2, 3}
	// var nums2 = []int{1, 2, 3}

	// fmt.Println(slices.Equal(nums1, nums2))

	var nums = [][]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Println(nums)

}
