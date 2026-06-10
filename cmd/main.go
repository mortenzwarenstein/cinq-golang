package main

import (
	"fmt"
	"workshop/internal"
)

func main() {
	fmt.Print("Brainstorm session started\n")

	rootIdea := internal.NewThought(internal.GetThoughtFromInspiration())
	rootIdea.Spark()

	fmt.Println("Brainstorm session complete")
}
