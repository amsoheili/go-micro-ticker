package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan time.Time)
	go tickReciever(ch)
	ticker(ch)
}

func ticker(ch chan<- time.Time) {
	for i := 0; i < 10; i++ {
		ch <- time.Now()
		time.Sleep(1 * time.Second)
	}
	close(ch)
}

func tickReciever(ch <-chan time.Time) {
	for v := range ch {
		fmt.Println(v)
	}
}
