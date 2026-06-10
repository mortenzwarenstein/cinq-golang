package main

import (
	"fmt"
	"workshop/internal"
)

type Example struct {
	Name string
}

func NewExample(name string) *Example {
	return &Example{Name: name}
}

func (e *Example) Print() {
	fmt.Println(e.Name)
}

func main() {
	x := 21
	var y int

	y = 21
	fmt.Printf("Hello, %d+%d=%d\n", x, y, x+y)

	x, y = namedReturnVars()
	fmt.Printf("Hello, %d+%d=%d\n", x, y, x+y)

	i, j := unnamedReturnVars()
	fmt.Printf("%s, %s\n", i, j)

	publicFuncResponse := internal.PublicFunc()
	fmt.Println(publicFuncResponse)

	example := NewExample("Example")
	example.Print()
}

func unnamedReturnVars() (string, string) {
	return "Hello", "CINQ"
}

func namedReturnVars() (x, y int) {
	x = 10
	y = 32
	return
}
