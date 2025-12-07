package main

import "fmt"

type speaker interface {
	speak()
}

type english struct{}
type russian struct{}

func (e english) speak() {
	fmt.Println("Hello World")
}

func (c russian) speak() {
	fmt.Println("здрасте")
}

func sayHello(s speaker) {
	s.speak()
}

func main() {
	var s speaker

	e := english{}
	c := russian{}

	s = e
	s.speak()

	s = c
	s.speak()

	fmt.Println("Используя функцию sayHello:")
	sayHello(english{})
	sayHello(russian{})
}
