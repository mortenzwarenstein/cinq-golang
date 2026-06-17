package main

import (
	"fmt"
	"workshop/internal"
)

func main() {
	fmt.Print("Brainstorm session started\n")

	thought := internal.NewThought(internal.GetThoughtFromInspiration())
	thought.Spark()

	fmt.Println("Brainstorm session complete")
}
