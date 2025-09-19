package main

import (
	"fmt"
	"maps"
)

//maps=> associative data structure
// maps => hash, object, dict

func main() {
	// creating map
	// m := make(map[string]string)
	// // setting an elements
	// m["name"] = "golang"

	// //get an element
	// fmt.Println(m["name"])

	// m := make(map[string]int)
	// m["age"] = 30
	// m["price"] = 140
	// fmt.Println(m["age"], m["price"])
	// fmt.Println(len(m))
	m := map[string]int{"price": 40, "phone": 3}
	v, ok := m["phone"]
	fmt.Println(v)
	if ok {
		fmt.Println("all ok")
	} else {
		fmt.Println("not ok ")
	}

	m1 := map[string]int{"age": 20, "phones": 8}
	m2 := map[string]int{"age": 20, "phones": 8}
	fmt.Println(maps.Equal(m1, m2))
}
