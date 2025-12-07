// All material is licensed under the Apache License Version 2.0, January 2004
// http://www.apache.org/licenses/LICENSE-2.0

// Implement a generic map type.
package main

import "fmt"

// Declare a generic type named keymap that uses an underlying type of map
// with a key of type string and a value of some type T.
type keymap[T any] map[string]T

// Implement a method named set that accepts a key of type string and a value
// of type T.
func (km keymap[T]) set(key string, value T) {
	km[key] = value
}

// Implement a method named get that accepts a key of type string and return
// a value of type T and true or false if the key is found.
func (km keymap[T]) get(key string) (T, bool) {
	value, found := km[key]
	return value, found
}

func main() {
	// Construct a value of type keymap that stores integers.
	intMap := make(keymap[int])

	// Add a value with key "jack" and a value of 10.
	intMap.set("jack", 10)

	// Add a value with key "jill" and a value of 20.
	intMap.set("jill", 20)

	// Get the value for "jack" and verify it's found.
	valueJack, foundJack := intMap.get("jack")

	// Print the value for the key "jack".
	if foundJack {
		fmt.Printf("Value for 'jack': %d\n", valueJack)
	} else {
		fmt.Println("Key 'jack' not found")
	}

	// Get the value for "jill" and verify it's found.
	valueJill, foundJill := intMap.get("jill")

	// Print the value for the key "jill".
	if foundJill {
		fmt.Printf("Value for 'jill': %d\n", valueJill)
	} else {
		fmt.Println("Key 'jill' not found")
	}
}
