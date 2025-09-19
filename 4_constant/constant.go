package main

import "fmt"

//const name = "golang"

func main() {
	//const name = "golang"
	// constant for grouping
	const (
		port = 5000
		host = "local_host"
	)
	fmt.Println(port, host)
}
