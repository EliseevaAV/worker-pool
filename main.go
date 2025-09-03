package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func worker(id int, ch <-chan int) {

	for x := range ch {
		fmt.Printf("[worker %d] получил %d\n", id, x)
	}

}

func main() {

	if len(os.Args) < 2 {
		fmt.Printf("Использование: go run main.go <количество_воркеров>")
		return
	}
	n, err := strconv.Atoi(os.Args[1])

	if err != nil || n <= 0 {
		fmt.Printf("Ошибка: количество воркеров должно быть положительным числом, напрмер: go run main.go 3")
		return
	}

	ch := make(chan int, 16)
	for i := 1; i <= n; i++ {
		go worker(i, ch)
	}
	counter := 1
	for {
		ch <- counter
		counter++
		time.Sleep(200 * time.Millisecond)
	}

}
