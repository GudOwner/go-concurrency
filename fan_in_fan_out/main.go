package main

import (
	"log"
	"sync"
	"time"
)

func generate(workNum int) <-chan int {
	ch := make(chan int)

	go func() {
		for i := 1; i <= workNum; i++ {
			ch <- i
		}
		close(ch)
	}()
	return ch
}

func worker(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for i := range in {
			time.Sleep(time.Second)
			out <- i * 2
		}
		close(out)
	}()
	return out
}

func merge(channels ...<-chan int) <-chan int {
	globalOut := make(chan int)
	wg := &sync.WaitGroup{}

	for _, ch := range channels {
		wg.Add(1)
		go func(c <-chan int) {
			for v := range c {
				globalOut <- v
			}
			wg.Done()
		}(ch)
	}
	go func() {
		wg.Wait()
		close(globalOut)
	}()
	return globalOut
}
func main() {
	g := generate(10)
	ch1 := worker(g)
	ch2 := worker(g)
	ch3 := worker(g)

	mergeCh := merge(ch1, ch2, ch3)
	for res := range mergeCh {
		log.Printf("result : %d", res)
	}
}
