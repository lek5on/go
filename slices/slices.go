package main

import "fmt"

func main() {
	// Часть А
	var nums []int
	for i := 1; i <= 10; i++ {
		nums = append(nums, i)
	}

	fmt.Println("Срез чисел:")
	for _, v := range nums {
		fmt.Println(v)
	}

	// Часть Б
	words := []string{"Go", "Python", "Java", "C++", "Rust"}
	fmt.Println("\nВсе элементы среза words:")
	for _, v := range words {
		fmt.Println(v)
	}

	subSlice := words[1:3]
	fmt.Println("\nНовый срез (индексы 1 и 2):")
	for i, v := range subSlice {
		fmt.Printf("Индекс: %d, значение: %s\n", i+1, v)
	}
}
