package main

import (
	"fmt"
	"math/rand"
	"time"
)

func generateNumbers(ch chan int, done chan bool) {
	for {
		select {
		case <-done:
			return
		default:
			time.Sleep(200 * time.Millisecond)
			ch <- rand.Intn(100)
		}
	}
}

func checkParity(numbers chan int, messages chan string, done chan bool) {
	for {
		select {
		case <-done:
			return
		case chislo := <-numbers:
			if chislo%2 == 0 {
				messages <- fmt.Sprintf("Число %d — чётное", chislo)
			} else {
				messages <- fmt.Sprintf("Число %d — нечётное", chislo)
			}
		}
	}
}

func task3() {
	fmt.Println("\nЗадание 3.")
	numbers := make(chan int)
	messages := make(chan string)
	done := make(chan bool)

	go generateNumbers(numbers, done)
	go checkParity(numbers, messages, done)

	for i := 0; i < 5; i++ {
		select {
		case chislo := <-numbers:
			fmt.Println("Сгенерировано:", chislo)
		case msg := <-messages:
			fmt.Println("Результат:", msg)
		}
	}

	time.Sleep(300 * time.Millisecond) // Даем горутинам завершить текущий цикл без блокировки
	close(done)
}