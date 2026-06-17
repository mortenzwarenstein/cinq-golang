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

	//  define a var of type slice (array-like in golang), initializes a slice with 3 capacity.
	listOfValues := make([]int, 3)
	// loop over the slice and fill them with the index value
	for idx := range listOfValues {
		listOfValues[idx] = idx + 5
	}

	/* use _ for values you don't want to use for multiple return values or omit them if they are last:
	in loops you can do the following things:
	for idx := range listOfValues { ... } - omits value
	for _, val := range listOfValues { ... } - omits idx
	for idx, val := range listOfValues { ... } - uses both
	*/
	for _, val := range listOfValues {
		fmt.Printf("%d\n", val)
	}

	// define a pointer variable that holds the address of x
	pointerToX := &x // & points to the address of x
	// dereference the pointer with * to read or modify the original variable
	*pointerToX = 99
	fmt.Printf("Original var x changed via pointer: %d\n", x)
}

func unnamedReturnVars() (string, string) {
	return "Hello", "CINQ"
}

func namedReturnVars() (x, y int) {
	x = 10
	y = 32
	return
}
