package main

import (
	"fmt"
)

func main() {
	// i := 3
	// switch i {
	// case 1:
	// 	fmt.Println("one")
	// case 2:
	// 	fmt.Println("two")
	// case 3:
	// 	fmt.Println("three")
	// default:
	// 	fmt.Println("other")
	// }
	// multiple switch
	// switch time.Now().Weekday() {
	// case time.Saturday, time.Sunday:
	// 	fmt.Println("it is weekend")
	// default:
	// 	fmt.Println("it is weekdays")

	// }
	//-----type switch-----
	whoAmI := func(i interface{}) {
		switch i.(type) {
		case int:
			fmt.Println("it is integer")
		case string:
			fmt.Println("it is string")
		default:
			fmt.Println("others")
		}
	}
	whoAmI(25)
}
