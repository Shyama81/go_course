package main

import (
	"fmt"
	"slices"
)

//slices =>  dymanic array

func main() {
	//var nums = make([]int, 2, 5) // here 2 is length and 5 is capacity
	// capacity -> maximum number of elements it can fit
	// length: 2 => [0,0]
	//capacity: 5 => [0,0,_,_,_]=> 3 more slots availble for growth
	// nums = append(nums, 2)
	// var nums2 = make([]int, len(nums))

	// //copy funtion
	// copy(nums2, nums)
	// fmt.Println(nums, nums2)

	// //slice operator
	// var num = []int{1, 2, 3, 4}
	// fmt.Println(num[0:1])
	// fmt.Println(num[:2])
	// fmt.Println(num[1:])

	//slices package

	var num1 = []int{1, 2, 3}
	var num2 = []int{4, 5, 6}
	fmt.Println(slices.Equal(num1, num2))
}
