package main

import (
	"fmt"
	"math/rand"
	"time"
)

func faktorial() {
	fmt.Println("Факториал: начал работу")
	rezultat := 1
	for i := 2; i <= 10; i++ {
		rezultat *= i
		time.Sleep(200 * time.Millisecond)
	}
	fmt.Println("Факториал 10 =", rezultat)
}

func random() {
	fmt.Println("Рандом: начал работу")
	for i := 0; i < 3; i++ {
		time.Sleep(300 * time.Millisecond)
		fmt.Println("Случайное число:", rand.Intn(100))
	}
}

func summa() {
	fmt.Println("Сумма: начал работу")
	sum := 0
	for i := 1; i <= 5; i++ {
		sum += i
		time.Sleep(250 * time.Millisecond)
	}
	fmt.Println("Сумма ряда от 1 до 5 =", sum)
}

func task1() {
	fmt.Println("Задание 1.")
	go faktorial()
	go random()
	go summa()

	time.Sleep(2 * time.Second) 
	fmt.Println("Главная горутина завершена")
}