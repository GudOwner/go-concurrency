package main

import (
	"fmt"
	"sync"
	"time"
)

const workNum = 30
const worker = 3

func WorkerPool(id int, job <-chan int, res chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for j := range job {
		fmt.Printf("Worker ID: %d  take job:%d\n", id, j)
		time.Sleep(time.Second)
		fmt.Printf("Worker ID: %d  finished job:%d\n", id, j)
		res <- j * 2
	}
}

func main() {
	wg := sync.WaitGroup{}
	jobCh := make(chan int, workNum)
	resultCh := make(chan int, workNum)

	for w := 1; w <= worker; w++ {
		wg.Add(1)
		go WorkerPool(w, jobCh, resultCh, &wg)

	}

	for j := 1; j <= workNum; j++ {
		jobCh <- j
	}
	close(jobCh)

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	for r := range resultCh {
		fmt.Printf("result : %d", r)
	}
}
