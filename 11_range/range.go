package main

import "fmt"

//range=> iterating over data structure

func main() {
	// m := []int{1, 2, 3}
	// for i, num := range m {
	// 	fmt.Println(i, num)
	// }
	m := map[string]string{"fname": "shyama", "lname": "mainali"}
	for k, v := range m {
		fmt.Println(k, v)
	}
}
