package main

import "fmt"

func main() {
	var arr1 [5]string
	arr2 := [5]string{"Go", "Python", "Java", "C++", "Rust"}

	arr1 = arr2

	fmt.Println("Первый массив после присваивания второго:", arr1)

	for i, v := range arr1 {
		fmt.Printf("Элемент %d: значение = %s, адрес = %p\n", i, v, &arr1[i])
	}
}
