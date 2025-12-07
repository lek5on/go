package main

import (
	"fmt"
	"myproject/toy"
)

func main() {
	// Используем функцию New для создания значения типа toy.
	myToy := toy.New("Робот-трансформер", 0.5)

	// Отображаем экспортированные поля.
	fmt.Printf("Название: %s, Вес: %.2f кг\n", myToy.Name, myToy.Weight)

	// Используем методы для обновления неэкспортированных полей.
	myToy.SetOnHand(100)
	myToy.SetSold(25)

	// Используем методы для отображения значений неэкспортированных полей.
	fmt.Printf("В наличии: %d\n", myToy.OnHand())
	fmt.Printf("Продано: %d\n", myToy.Sold())
}
