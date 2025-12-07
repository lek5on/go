package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func main() {
	const targetOddNumbers = 100
	const numWorkers = 5 // Размер пула работников

	// Канал для получения нечетных чисел.
	// Размер буфера можно сделать равным targetOddNumbers,
	// чтобы избежать блокировок при отправке, если все работники закончили.
	// Но так как работники могут закончить раньше, чем будет достигнут target,
	// буфер может быть меньше или равен количеству работников.
	// Для простоты сделаем его равным target, хотя это может быть избыточно.
	// Лучше использовать unbuffered channel и context для отмены.
	oddCh := make(chan int, targetOddNumbers)

	// Канал для сигнала остановки.
	// close(stopCh) сигнализирует всем работникам остановиться.
	stopCh := make(chan struct{})

	var wg sync.WaitGroup

	// Запускаем пул работников.
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker(i, oddCh, stopCh, &wg)
	}

	// Горутина-агрегатор, которая собирает нечетные числа.
	// Как только собирает 100, закрывает канал stopCh.
	go func() {
		count := 0
		for {
			select {
			case num := <-oddCh:
				count++
				fmt.Printf("Aggregator: Received odd number %d (%d/%d)\n", num, count, targetOddNumbers)
				if count >= targetOddNumbers {
					fmt.Println("Aggregator: Target reached. Stopping workers.")
					close(stopCh) // Сигнализируем всем работникам остановиться
					return
				}
			case <-time.After(15 * time.Second): // Защита от бесконечного ожидания
				fmt.Println("Aggregator: Timeout reached. Stopping workers.")
				close(stopCh)
				return
			}
		}
	}()

	// Ждем завершения всех работников.
	wg.Wait()
	fmt.Println("All workers finished.")
}

// worker генерирует случайные числа, проверяет на четность и отправляет нечетные.
func worker(id int, oddCh chan<- int, stopCh <-chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-stopCh:
			// Получен сигнал остановки.
			fmt.Printf("Worker %d: Received stop signal. Exiting.\n", id)
			return
		default:
			// Генерируем случайное число.
			num := rand.Intn(1000) // Например, от 0 до 999
			// Проверяем на четность.
			if num%2 != 0 { // Нечетное
				select {
				case oddCh <- num:
					// Успешно отправлено
				case <-stopCh:
					// Канал может быть заблокирован, но пришел сигнал остановки.
					// Выходим.
					fmt.Printf("Worker %d: Channel blocked, stop signal received. Exiting.\n", id)
					return
				}
			}
			// Если число четное, просто продолжаем цикл.
			// Добавим небольшую задержку, чтобы не перегружать CPU.
			time.Sleep(time.Duration(rand.Intn(10)) * time.Millisecond)
		}
	}
}
