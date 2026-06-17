package main

import (
	"fmt"
	"workshop/internal"
)

func main() {
	const amountOfThoughts = 5

	fmt.Print("Brainstorm session started\n")

	thoughts := make([]*internal.Thought, amountOfThoughts)
	for i := range thoughts {
		thoughts[i] = internal.NewThought(internal.GetThoughtFromInspiration())
	}

	for _, thought := range thoughts {
		thought.Spark()
	}

	fmt.Println("Brainstorm session complete")
}
