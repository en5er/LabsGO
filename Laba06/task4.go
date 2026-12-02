package main

import (
	"fmt"
	"sync"
)

var (
	schyotchik int
	mutex      sync.Mutex
)

func increaseWithMutex(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 5000; i++ {
		mutex.Lock()
		schyotchik++
		mutex.Unlock()
	}
}

func increaseWithoutMutex(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 5000; i++ {
		schyotchik++
	}
}

func task4() {
	fmt.Println("\nЗадание 4.")
	var wg sync.WaitGroup

	schyotchik = 0
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go increaseWithMutex(&wg)
	}
	wg.Wait()
	fmt.Println("С мьютексом:", schyotchik)

	schyotchik = 0
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go increaseWithoutMutex(&wg)
	}
	wg.Wait()
	fmt.Println("Без мьютекса:", schyotchik)
}