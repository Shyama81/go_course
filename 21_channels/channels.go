package main

import (
	"fmt"
	"time"
)

// -------sending-----------
//
//	func processNum(numChan chan int) {
//		for num := range numChan {
//			fmt.Println("processing number", num)
//			time.Sleep(time.Second * 2)
//		}
//	}
//
// -----------receiving------------
//
//	func sum(result chan int, num1 int, num2 int) {
//		numResult := num1 + num2
//		result <- numResult
//	}
//
//	func task(done chan bool) {
//		defer func() {
//			done <- true
//		}()
//		fmt.Println("processing...")
//	}
func emailSender(emailChan chan string, done chan bool) {
	defer func() {
		done <- true
	}()
	for email := range emailChan {
		fmt.Println("sending email to", email)
		time.Sleep(time.Second)
	}
}
func main() {
	//----receiving-----
	// result := make(chan int)
	// go sum(result, 4, 5)
	// res := <-result
	// fmt.Println(res)
	//----sending---
	// numChan := make(chan int)
	// go processNum(numChan)
	// for {
	// 	numChan <- rand.Intn(100)
	// }

	// time.Sleep(time.Second * 2)
	// done := make(chan bool)
	// go task(done)
	// <-done //block
	// emailChan := make(chan string, 100)
	// done := make(chan bool)
	// go emailSender(emailChan, done)
	// for i := 0; i < 5; i++ {
	// 	emailChan <- fmt.Sprintf("%d@gmail.com")
	// }
	// fmt.Println("done sending")
	// close(emailChan)
	// <-done
	chan1 := make(chan int)
	chan2 := make(chan string)
	go func() {
		chan1 <- 10

	}()
	go func() {
		chan2 <- "shyama"
	}()
	for i := 0; i < 2; i++ {
		select {
		case chan1Val := <-chan1:
			fmt.Println("received data from chan1", chan1Val)
		}
	}

}
