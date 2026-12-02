package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

//ЗАДАНИЕ 1 
func runTCP1() {
	listener, _ := net.Listen("tcp", ":8080")
	defer listener.Close()
	fmt.Println("Задание 1: TCP-сервер запущен на :8080")

	for {
		conn, _ := listener.Accept()
		go func(c net.Conn) {
			defer c.Close()
			scanner := bufio.NewScanner(c)
			for scanner.Scan() {
				fmt.Println("[Задание 1] Сервер получил:", scanner.Text())
				c.Write([]byte("Сервер получил твое сообщение\n"))
			}
		}(conn)
	}
}

//ЗАДАНИЕ 3
func runTCP3Async() {
	listener, _ := net.Listen("tcp", ":8081")
	defer listener.Close()
	fmt.Println("Задание 3: Асинхронный TCP-сервер запущен на :8081")
	
	var wg sync.WaitGroup
	for {
		conn, _ := listener.Accept()
		wg.Add(1)
		go func(c net.Conn) {
			defer wg.Done()
			defer c.Close()
			scanner := bufio.NewScanner(c)
			for scanner.Scan() {
				fmt.Println("[Задание 3] Клиент прислал:", scanner.Text())
			}
		}(conn)
	}
}

//ЗАДАНИЕ 4 
func runHTTP4() {
	mux := http.NewServeMux()
	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("[Задание 4] Запрос GET /hello")
		fmt.Fprintf(w, "Привет, мир!")
	})
	mux.HandleFunc("/data", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Только POST", http.StatusMethodNotAllowed)
			return
		}
		var data map[string]interface{}
		json.NewDecoder(r.Body).Decode(&data)
		fmt.Printf("[Задание 4] Получен POST /data: %v\n", data)
		fmt.Fprintf(w, "JSON получен")
	})
	fmt.Println("Задание 4: HTTP-сервер запущен на :8082")
	http.ListenAndServe(":8082", mux)
}

//ЗАДАНИЕ 5
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		fmt.Printf("[Задание 5] Middleware: %s %s - заняло %v\n", r.Method, r.URL.Path, time.Since(start))
	})
}

func runHTTP5() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Главная")
	})
	mux.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "О нас")
	})
	fmt.Println("Задание 5: HTTP с логированием на :8083")
	http.ListenAndServe(":8083", loggingMiddleware(mux))
}

//ЗАДАНИЕ 6
var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
var (
	clients = make(map[*websocket.Conn]string)
	mu      sync.Mutex
)

func handleConnections(w http.ResponseWriter, r *http.Request) {
	ws, _ := upgrader.Upgrade(w, r, nil)
	defer ws.Close()

	_, firstMsg, err := ws.ReadMessage()
	if err != nil {
		return
	}
	imya := string(firstMsg)
	fmt.Println("[Задание 6] В чат зашел:", imya)

	mu.Lock()
	clients[ws] = imya
	for client := range clients {
		client.WriteMessage(websocket.TextMessage, []byte("Система: "+imya+" зашел в чат"))
	}
	mu.Unlock()

	for {
		_, msg, err := ws.ReadMessage()
		if err != nil {
			fmt.Println("[Задание 6] Из чата вышел:", imya)
			mu.Lock()
			delete(clients, ws)
			mu.Unlock()
			break
		}
		fmt.Printf("[Задание 6] %s написал: %s\n", imya, string(msg))
		text := imya + ": " + string(msg)
		mu.Lock()
		for client := range clients {
			client.WriteMessage(websocket.TextMessage, []byte(text))
		}
		mu.Unlock()
	}
}

const htmlPage = `
<!DOCTYPE html>
<html>
<head><meta charset="utf-8"><title>Чат</title></head>
<body>
    <h2>WebSocket Чат</h2>
    <div id="chat" style="border: 1px solid black; height: 200px; overflow-y: scroll; margin-bottom: 10px;"></div>
    <input type="text" id="msg" placeholder="Сообщение...">
    <button onclick="sendMsg()">Отправить</button>
    <script>
        const imya = prompt("Введите ваше имя:");
        const ws = new WebSocket("ws://" + window.location.host + "/ws");
        const chat = document.getElementById("chat");
        ws.onopen = function() { ws.send(imya); };
        ws.onmessage = function(event) {
            const p = document.createElement("p");
            p.innerText = event.data;
            chat.appendChild(p);
            chat.scrollTop = chat.scrollHeight;
        };
        function sendMsg() {
            const input = document.getElementById("msg");
            if (input.value !== "") { ws.send(input.value); input.value = ""; }
        }
    </script>
</body>
</html>
`

func runWebSocket6() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, htmlPage)
	})
	mux.HandleFunc("/ws", handleConnections)
	fmt.Println("Задание 6: WebSocket-чат запущен на :8084")
	http.ListenAndServe(":8084", mux)
}

func openBrowser(url string) {
	var err error
	switch runtime.GOOS {
	case "windows":
		err = exec.Command("cmd", "/c", "start", url).Start()
	case "darwin":
		err = exec.Command("open", url).Start()
	case "linux":
		err = exec.Command("xdg-open", url).Start()
	}
	if err != nil {
		fmt.Println("Ошибка браузера:", err)
	}
}


func main() {
	fmt.Println("=== ЗАПУСК ВСЕХ ЗАДАНИЙ ===")
	
	go runTCP1()
	go runTCP3Async()
	go runHTTP4()
	go runHTTP5()
	go runWebSocket6()

	time.Sleep(1 * time.Second)
	
	openBrowser("http://localhost:8084")
	time.Sleep(300 * time.Millisecond)
	openBrowser("http://localhost:8084")

	//ВЫВОД ПОДСКАЗОК
	fmt.Println("\n========================================================")
	fmt.Println("СЕРВЕРА ЗАПУЩЕНЫ.")
	fmt.Println("========================================================")
	
	fmt.Println("\n[Задание 1] TCP-сервер 8080:")
	fmt.Println("curl.exe telnet://localhost:8080")

	fmt.Println("\n[Задание 3] Асинхронный TCP 8081:")
	fmt.Println("curl.exe telnet://localhost:8081")

	fmt.Println("\n[Задание 4] HTTP GET (просто запрос):")
	fmt.Println("curl.exe http://localhost:8082/hello")

	fmt.Println("\n[Задание 4] HTTP POST (JSON):")
	fmt.Println(`Invoke-RestMethod -Uri "http://localhost:8082/data" -Method Post -Body '{"name": "Andrey", "age": 20}' -ContentType "application/json"`)

	fmt.Println("\n[Задание 5] HTTP с Middleware:")
	fmt.Println("curl.exe http://localhost:8083/about")

	fmt.Println("\n[Задание 6] WebSocket:")
	fmt.Println("http://localhost:8084")

	fmt.Println("\n========================================================")
	fmt.Println("Нажмите Ctrl+C для выхода.")

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	fmt.Println("\nСервера остановлены.")
}