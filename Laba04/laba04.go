package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// средний возраст по карте
func sredniyVozrast(lyudi map[string]int) float64 {
	if len(lyudi) == 0 {
		return 0
	}
	summa := 0
	for _, vozrast := range lyudi {
		summa += vozrast
	}
	return float64(summa) / float64(len(lyudi))
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	// Задание 1
	fmt.Println("Задание 1.")
	lyudi := map[string]int{
		"Андрей": 20,
		"Иван":   25,
		"Мария":  22,
	}
	lyudi["Ольга"] = 30

	fmt.Println("Все записи:")
	for imya, vozrast := range lyudi {
		fmt.Printf("%s — %d\n", imya, vozrast)
	}

	// Задание 2
	fmt.Println("\n Задание 2.")
	fmt.Printf("Средний возраст: %.2f\n", sredniyVozrast(lyudi))

	// Задание 3
	fmt.Println("\n Задание 3.")
	fmt.Print("Введите имя для удаления: ")
imyaUdalyat, _ := reader.ReadString('\n')
	imyaUdalyat = strings.TrimSpace(imyaUdalyat)

	if _, est := lyudi[imyaUdalyat]; est {
		delete(lyudi, imyaUdalyat)
		fmt.Println("Удалено. Осталось:")
		for imya, vozrast := range lyudi {
			fmt.Printf("%s — %d\n", imya, vozrast)
		}
	} else {
		fmt.Println("Такого имени нет")
	}

	// Задание 4
	fmt.Println("\n Задание 4.")
	fmt.Print("Введите строку: ")
stroka, _ := reader.ReadString('\n')
	stroka = strings.TrimSpace(stroka)
	fmt.Println("В верхнем регистре:", strings.ToUpper(stroka))

	// Задание 5
	fmt.Println("\n Задание 5.")
	fmt.Print("Введите числа через пробел: ")
strokaChisel, _ := reader.ReadString('\n')
	chasti := strings.Fields(strokaChisel)

	summa := 0
	for _, chast := range chasti {
		chislo, oshibka := strconv.Atoi(chast)
		if oshibka != nil {
			fmt.Println("Не число:", chast)
			return
		}
		summa += chislo
	}
	fmt.Println("Сумма:", summa)

	// Задание 6
	fmt.Println("\n Задание 6.")
	fmt.Print("Введите числа через пробел: ")
strokaMassiv, _ := reader.ReadString('\n')
	chastiMassiv := strings.Fields(strokaMassiv)

	chisla := make([]int, 0, len(chastiMassiv))
	for _, chast := range chastiMassiv {
		chislo, oshibka := strconv.Atoi(chast)
		if oshibka != nil {
			fmt.Println("Не число:", chast)
			return
		}
		chisla = append(chisla, chislo)
	}

	fmt.Print("В обратном порядке: ")
	for i := len(chisla) - 1; i >= 0; i-- {
		fmt.Print(chisla[i], " ")
	}
	fmt.Println()
}