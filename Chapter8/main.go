package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	chanl := make(chan string, 5)
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(s int, ch chan<- string) {
			defer wg.Done()
			fmt.Println("go rutine no. ", s, chanl)
			time.Sleep(2 * time.Second)
			message := fmt.Sprintf("Goroutine %d finished work", s)
			ch <- message
			fmt.Println("go rutine no. ", i, " done")
		}(i, chanl)
	}

	func() {
		wg.Wait()
		close(chanl)
	}()

	for msg := range chanl {
		fmt.Println("Message from goroutine:", msg)
	}

	fmt.Println("process is done")

}
