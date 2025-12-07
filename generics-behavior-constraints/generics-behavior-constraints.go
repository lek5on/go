// All material is licensed under the Apache License Version 2.0, January 2004
// http://www.apache.org/licenses/LICENSE-2.0

// Implement a generic function named marshal that can marshal JSON but only
// accepts values that implement the json.Marshaler interface.
package main

// Add imports.
import (
	"encoding/json"
	"fmt"
)

// Declare the generic function named marshal that can accept only values
// of type T that implement the json.Marshaler interface.
func marshal[T json.Marshaler](value T) ([]byte, error) {
	return value.MarshalJSON() // Вызываем метод интерфейса напрямую
}

// Define a type names user with two fields, name and email.
type user struct {
	Name  string `json:"name"`  // Экспортированное поле
	Email string `json:"email"` // Экспортированное поле
}

// Implement a method that implements the json.Marshaler interface. Have the
// method return a value of type user as JSON.
// Используем анонимную структуру для избежания рекурсии.
func (u user) MarshalJSON() ([]byte, error) {
	// Создаем анонимную структуру с нужными полями и тегами.
	// Это гарантирует, что при вызове json.Marshal на этой анонимной структуре
	// не будет вызван метод MarshalJSON от типа user.
	return json.Marshal(struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}{
		Name:  u.Name, // Копируем значения из оригинальной структуры
		Email: u.Email,
	})
}

func main() {

	// Construct a value of type user.
	myUser := user{
		Name:  "Alice", // Используем экспортированные поля
		Email: "alice@example.com",
	}

	// Call the generic marshal function.
	jsonBytes, err := marshal(myUser)

	// Check for errors during marshaling.
	if err != nil {
		fmt.Printf("Error marshaling to JSON: %v\n", err)
		return
	}

	// Display the returned JSON.
	fmt.Printf("Marshaled JSON: %s\n", jsonBytes)
}
