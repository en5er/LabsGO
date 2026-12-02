package main

import (
	"fmt"
	"time"
)

type Request struct {
	a, b     float64
	operator string
}

type Response struct {
	result float64
	err    error
}

func calculator(requests chan Request, responses chan Response) {
	for req := range requests {
		time.Sleep(300 * time.Millisecond)
		var res Response
		switch req.operator {
		case "+":
			res.result = req.a + req.b
		case "-":
			res.result = req.a - req.b
		case "*":
			res.result = req.a * req.b
		case "/":
			if req.b == 0 {
				res.err = fmt.Errorf("деление на ноль")
			} else {
				res.result = req.a / req.b
			}
		default:
			res.err = fmt.Errorf("неизвестный оператор")
		}
		responses <- res
	}
	close(responses) // ОБЯЗАТЕЛЬНО закрываем каанал, чтобы main завершил чтение
}

func task5() {
	fmt.Println("\nЗадание 5.")
	requests := make(chan Request)
	responses := make(chan Response)

	go calculator(requests, responses)

	go func() {
		requests <- Request{a: 10, b: 5, operator: "+"}
		requests <- Request{a: 10, b: 5, operator: "*"}
		requests <- Request{a: 10, b: 0, operator: "/"}
		close(requests)
	}()

	for res := range responses {
		if res.err != nil {
			fmt.Println("Ошибка:", res.err)
		} else {
			fmt.Println("Результат:", res.result)
		}
	}
}