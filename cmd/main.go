package main

import (
	"fmt"
	"sync"
	"workshop/internal"
)

func main() {
	const amountOfThoughts = 5

	fmt.Print("Brainstorm session started\n")
	thoughts := make([]*internal.Thought, amountOfThoughts)
	for i := range thoughts {
		thoughts[i] = internal.NewThought(internal.GetThoughtFromInspiration())
	}

	var wg sync.WaitGroup
	for _, thought := range thoughts {
		wg.Add(1)
		go thought.Spark(&wg)
	}
	wg.Wait()

	fmt.Println("Brainstorm session complete")
}
