// All material is licensed under the Apache License Version 2.0, January 2004
// http://www.apache.org/licenses/LICENSE-2.0

// Implement a generic function named copyfy that is constrained to only
// making copies of slices of type string or int.
package main

import "fmt"

// Declare an interface named copyer that creates a constraint on
// string and int.
type copyer interface {
	string | int
}

// Implement a generic function named copyfy that accepts a slice of some
// type T but constrained on the copyer interface.
func copyfy[T copyer](slice []T) []T {
	// Создаем новый срез той же длины и емкости.
	copiedSlice := make([]T, len(slice))
	// Копируем элементы из оригинального среза в новый.
	copy(copiedSlice, slice)
	return copiedSlice
}

func main() {

	// Construct a slice of string with three values.
	stringSlice := []string{"apple", "banana", "cherry"}

	// Call the copyfy function to make a copy of the slice.
	copiedStringSlice := copyfy(stringSlice)

	// Display the slice and the copy.
	fmt.Println("Original string slice:", stringSlice)
	fmt.Println("Copied string slice:  ", copiedStringSlice)

	// Construct a slice of int with three values.
	intSlice := []int{10, 20, 30}

	// Call the copyfy function to make a copy of the slice.
	copiedIntSlice := copyfy(intSlice)

	// Display the slice and the copy.
	fmt.Println("Original int slice:", intSlice)
	fmt.Println("Copied int slice:  ", copiedIntSlice)

	// Пример ошибки компиляции:
	// floatSlice := []float64{1.1, 2.2, 3.3}
	// copiedFloatSlice := copyfy(floatSlice) // Ошибка: float64 не удовлетворяет ограничению copyer
}
