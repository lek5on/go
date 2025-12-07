package main

import "fmt"

func main() {
	type User struct {
		Name  string
		Email string
		Age   int
	}

	user := User{
		Name:  "Алексей",
		Email: "aleksey@example.com",
		Age:   20,
	}

	fmt.Println("Имя:", user.Name)
	fmt.Println("Электронная почта:", user.Email)
	fmt.Println("Возраст:", user.Age)

	anon := struct {
		Country string
		City    string
		Active  bool
	}{
		Country: "Германия",
		City:    "Берлин",
		Active:  true,
	}

	fmt.Println("\nАнонимная структура:", anon)
}
