// All material is licensed under the Apache License Version 2.0, January 2004
// http://www.apache.org/licenses/LICENSE-2.0

// Implement a generic stack type.
package main

import (
	"errors"
	"fmt"
)

// Declare a generic type named stack that uses a struct with a single
// field named data declared as a slice of some type T.
type stack[T any] struct {
	data []T
}

// Declare a method named push that accepts a value of some type T and appends
// the value to the slice.
func (s *stack[T]) push(value T) {
	s.data = append(s.data, value)
}

// Declare a method named pop that returns the latest value of some type T
// that was appended to the slice and an error.
func (s *stack[T]) pop() (T, error) {
	var zero T // Объявляем значение нулевого типа T
	if len(s.data) == 0 {
		return zero, errors.New("stack is empty")
	}
	// Получаем индекс последнего элемента
	lastIndex := len(s.data) - 1
	// Сохраняем значение
	value := s.data[lastIndex]
	// Удаляем последний элемент
	s.data = s.data[:lastIndex]
	return value, nil
}

// =============================================================================

func main() {

	// Constructs a value of type stack that stores integers.
	intStack := &stack[int]{}

	// Push the values of 10 and 20 to the stack.
	intStack.push(10)
	intStack.push(20)

	// Pop a value from the stack.
	value1, err1 := intStack.pop()
	// Print the value that was popped.
	if err1 != nil {
		fmt.Println("Error:", err1)
	} else {
		fmt.Printf("Popped value: %d\n", value1)
	}

	// Pop another value from the stack.
	value2, err2 := intStack.pop()
	// Print the value that was popped.
	if err2 != nil {
		fmt.Println("Error:", err2)
	} else {
		fmt.Printf("Popped value: %d\n", value2)
	}

	// Pop another value from the stack. This should
	// return an error.
	value3, err3 := intStack.pop()
	// Print the value that was popped.
	if err3 != nil {
		fmt.Println("Error:", err3)
	} else {
		fmt.Printf("Popped value: %d\n", value3)
	}
}
