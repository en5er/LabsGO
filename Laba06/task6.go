package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, jobs <-chan string, results chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for stroka := range jobs {
		fmt.Printf("Воркер %d взял задачу: %s\n", id, stroka)
		time.Sleep(500 * time.Millisecond)
		
		runy := []rune(stroka)
		for i, j := 0, len(runy)-1; i < j; i, j = i+1, j-1 {
			runy[i], runy[j] = runy[j], runy[i]
		}
		results <- string(runy)
	}
}

func task6() {
	fmt.Println("\nЗадание 6.")
	stroki := []string{"привет", "программирование", "воркеры", "каналы", "Go"}
	
	jobs := make(chan string, len(stroki))
	results := make(chan string, len(stroki))
	
	var wg sync.WaitGroup
	
	kolichestvoVorkerov := 3
	for w := 1; w <= kolichestvoVorkerov; w++ {
		wg.Add(1)
		go worker(w, jobs, results, &wg)
	}

	for _, s := range stroki {
		jobs <- s
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	fmt.Println("--- Результаты ---")
	for res := range results {
		fmt.Println(res)
	}
}