package main

import (
	"errors"
	"fmt"
)

type User struct {
	Name  string
	Email string
	Age   int
}

func NewUser(name, email string, age int) (*User, error) {
	if name == "" || email == "" || age <= 0 {
		return nil, errors.New("некорректные данные пользователя")
	}
	return &User{Name: name, Email: email, Age: age}, nil
}

func main() {
	user1, err1 := NewUser("Алексей", "aleksey@example.com", 19)
	if err1 != nil {
		fmt.Println("Ошибка:", err1)
	} else {
		fmt.Println("Пользователь 1:", *user1)
	}

	_, err2 := NewUser("", "wrong@example.com", 0)
	if err2 != nil {
		fmt.Println("Ошибка при создании пользователя 2:", err2)
	}
}
