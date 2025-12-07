// All material is licensed under the Apache License Version 2.0, January 2004
// http://www.apache.org/licenses/LICENSE-2.0

// Implement a generic function that can marshal JSON.
package main

// Add imports.
import (
	"encoding/json"
	"fmt"
)

// Implement the generic function named marshal that can accept any value
// of type T and marshal that value into JSON.
func marshal[T any](value T) ([]byte, error) {
	return json.Marshal(value)
}

// Declare a struct type named User with two fields, Name and Age.
type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {
	// Construct a value of type User.
	user := User{
		Name: "Alice",
		Age:  30,
	}

	// Call the generic marshal function.
	jsonBytes, err := marshal(user)

	// Check for errors during marshaling.
	if err != nil {
		fmt.Printf("Error marshaling to JSON: %v\n", err)
		return
	}

	// Print the JSON produced by the marshal function.
	fmt.Printf("Marshaled JSON: %s\n", jsonBytes)
}
