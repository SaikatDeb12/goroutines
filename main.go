package main

import (
	"fmt"
	"time"
)

func task1(id int) {
	fmt.Println("Task with id: %d", id)
	time.Sleep(time.Second)
}

func task2(id int) {
	fmt.Println("Task with id: %d", id)
	time.Sleep(time.Second)
}

func main() {

	go task1(123)
	go task1(546)
	time.Sleep(2 * time.Second)
}
