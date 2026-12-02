package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/jedib0t/go-pretty/v6/table"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

var sessionToken string

func main() {
	fmt.Println("=== Клиент REST API (Лабораторная 9) ===")
	fmt.Println("Подключение к серверу: http://localhost:8085")

	// Задание 4
	sessionToken = "fake-jwt-token-for-laba9"
	fmt.Println("Авторизация выполнена, токен сохранен.")

	for {
		fmt.Println("\n--- МЕНЮ ---")
		fmt.Println("1. Показать всех пользователей")
		fmt.Println("2. Добавить пользователя")
		fmt.Println("3. Обновить пользователя")
		fmt.Println("4. Удалить пользователя")
		fmt.Println("0. Выход")
		fmt.Print("Выберите действие: ")

		var choice int
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			getUsers()
		case 2:
			createUser()
		case 3:
			updateUser()
		case 4:
			deleteUser()
		case 0:
			fmt.Println("Выход...")
			os.Exit(0)
		default:
			fmt.Println("Неверный выбор")
		}
	}
}

// Задание 1 и 2: Обработка ответов и вывод
func getUsers() {
	resp, err := http.Get("http://localhost:8085/users")
	if err != nil {
		fmt.Println("Ошибка подключения к серверу. Запущен ли Laba08?")
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var users []User
	json.Unmarshal(body, &users)

	if len(users) == 0 {
		fmt.Println("Список пуст.")
		return
	}

	// Задание 3: Красивый вывод 
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"ID", "Имя", "Возраст", "Email"})
	for _, u := range users {
		t.AppendRow(table.Row{u.ID, u.Name, u.Age, u.Email})
	}
	t.Render()
}

func createUser() {
	var name, email string
	var age int
	fmt.Print("Введите имя: ")
	fmt.Scanln(&name)
	fmt.Print("Введите возраст: ")
	fmt.Scanln(&age)
	fmt.Print("Введите email: ")
	fmt.Scanln(&email)

	u := User{Name: name, Age: age, Email: email}
	jsonData, _ := json.Marshal(u)

	req, _ := http.NewRequest("POST", "http://localhost:8085/users", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+sessionToken) // Отправляем токен

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == 201 {
		fmt.Println("Пользователь успешно добавлен!")
	} else {
		body, _ := io.ReadAll(resp.Body)
		fmt.Println("Ошибка сервера:", string(body))
	}
}

func updateUser() {
	var id, age int
	var name, email string
	fmt.Print("Введите ID пользователя для обновления: ")
	fmt.Scanln(&id)
	fmt.Print("Новое имя: ")
	fmt.Scanln(&name)
	fmt.Print("Новый возраст: ")
	fmt.Scanln(&age)
	fmt.Print("Новый email: ")
	fmt.Scanln(&email)

	u := User{Name: name, Age: age, Email: email}
	jsonData, _ := json.Marshal(u)

	url := fmt.Sprintf("http://localhost:8085/users/%d", id)
	req, _ := http.NewRequest("PUT", url, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+sessionToken)

	client := &http.Client{}
	resp, _ := client.Do(req)
	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		fmt.Println("Пользователь обновлен!")
	} else {
		fmt.Println("Ошибка обновления (возможно, неверный ID)")
	}
}

func deleteUser() {
	var id int
	fmt.Print("Введите ID пользователя для удаления: ")
	fmt.Scanln(&id)

	url := fmt.Sprintf("http://localhost:8085/users/%d", id)
	req, _ := http.NewRequest("DELETE", url, nil)
	req.Header.Set("Authorization", "Bearer "+sessionToken)

	client := &http.Client{}
	resp, _ := client.Do(req)
	defer resp.Body.Close()

	if resp.StatusCode == 204 {
		fmt.Println("Пользователь удален!")
	} else {
		fmt.Println("Ошибка удаления (возможно, неверный ID)")
	}
}
