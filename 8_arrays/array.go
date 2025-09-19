package main

import "fmt"

func main() {
	// zeroed values
	// var vals [4]int
	// vals[0] = 1
	// fmt.Println(vals)

	// var vals [3]bool
	// fmt.Println(vals)

	// var name [3]string
	// name[1] = "golang"
	// fmt.Println(name)
	// num := [3]int{1, 2, 3}
	// fmt.Println(num)
	num := [3][3]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	fmt.Println(num)

}
