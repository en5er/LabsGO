package main

import "fmt"

func generateFibonacci(ch chan int) {
	a, b := 0, 1
	for i := 0; i < 10; i++ {
		ch <- a
		a, b = b, a+b
	}
	close(ch)
}

func task2() {
	fmt.Println("\nЗадание 2.")
	ch := make(chan int)

	go generateFibonacci(ch)

	for chislo := range ch {
		fmt.Println("Получено:", chislo)
	}
	fmt.Println("Канал закрыт, чтение завершено")
}