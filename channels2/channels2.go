package main

import (
	"fmt"
	"math/rand"
	"sync"
)

func main() {
	const numNumbers = 100

	// Установим размер буфера равным количеству чисел,
	// чтобы отправки не блокировались.
	ch := make(chan int, numNumbers)
	var wg sync.WaitGroup

	wg.Add(numNumbers)

	// Запускаем 100 горутин.
	for i := 0; i < numNumbers; i++ {
		go func() {
			// Генерируем одно случайное число.
			num := rand.Intn(1000) // Например, от 0 до 999
			// Отправляем его в канал.
			ch <- num
			wg.Done()
		}()
	}

	// Запускаем горутину для закрытия канала после завершения всех генераторов.
	go func() {
		wg.Wait()
		close(ch)
	}()

	// Главная горутина читает из канала и выводит числа.
	for num := range ch {
		fmt.Println(num)
	}
}
