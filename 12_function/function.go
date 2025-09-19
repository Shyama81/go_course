package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func getlanguages() (string, string, bool) {
	return "golang", "javascript", true
}
func main() {
	// result := add(3, 5)
	// fmt.Println(result)
	lang1, lang2, lang3 := getlanguages()
	fmt.Print(lang1, lang2, lang3)

}
