package main

import "fmt"

func main() {
	const untypedConst = 10
	const typedConst int = 20

	fmt.Println("Нетипизированная константа:", untypedConst)
	fmt.Println("Типизированная константа:", typedConst)

	var result int = 50 / 10
	fmt.Println("Результат деления типизированной переменной:", result)
}
