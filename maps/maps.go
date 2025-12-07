package main

import "fmt"

func main() {
	m := make(map[string]int)

	m["one"] = 1
	m["two"] = 2
	m["three"] = 3
	m["four"] = 4
	m["five"] = 5

	for key, value := range m {
		fmt.Printf("Ключ: %s, Значение: %d\n", key, value)
	}
}
