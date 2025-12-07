package main

import "fmt"

func main() {
	// Упражнение 1
	a := 20
	fmt.Println("Адрес переменной a:", &a)
	fmt.Println("Значение переменной a:", a)

	ptr := &a
	fmt.Println("\nАдрес указателя ptr:", &ptr)
	fmt.Println("Значение указателя ptr:", ptr)
	fmt.Println("Значение, на которое указывает ptr:", *ptr)

	// Упражнение 2
	type Person struct {
		Name string
		Age  int
	}

	p := Person{Name: "Алексей", Age: 20}
	fmt.Println("\nДо изменения:", p)

	changeAge := func(person *Person, newAge int) {
		person.Age = newAge
	}

	changeAge(&p, 25)
	fmt.Println("После изменения:", p)
}
