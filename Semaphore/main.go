package main

import (
	"log"
	"sync"
	"time"
)

const workNum = 30
const maxWorkers = 3

func main() {
	wg := &sync.WaitGroup{}
	sem := make(chan struct{}, maxWorkers)

	for i := 1; i <= workNum; i++ {
		wg.Add(1)
		go func(id int) {
			sem <- struct{}{}
			log.Printf("Querry %d is started.", id)
			time.Sleep(time.Second)
			log.Printf("Querry %d is finished!", id)
			<-sem
			wg.Done()
		}(i)
	}

	wg.Wait()
}
