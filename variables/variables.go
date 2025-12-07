package main

import "fmt"

func main() {
	var strZero string
	var intZero int
	var boolZero bool

	strLiteral := "Hello go!"
	intLiteral := 42
	boolLiteral := true

	fmt.Println("Нулевые значения:")
	fmt.Println("string:", strZero)
	fmt.Println("int:", intZero)
	fmt.Println("bool:", boolZero)

	fmt.Println("\nЛитеральные значения:")
	fmt.Println("string:", strLiteral)
	fmt.Println("int:", intLiteral)
	fmt.Println("bool:", boolLiteral)

	var pi float32 = float32(3.14)
	fmt.Println("\nЗначение Pi (float32):", pi)
}
