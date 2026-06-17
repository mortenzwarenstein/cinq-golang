package main

import (
	"fmt"
	"sync"
	"workshop/internal"
)

func main() {

	fmt.Print("Brainstorm session started\n")

	wg := &sync.WaitGroup{}
	wg.Add(1)
	thought := internal.NewThought(internal.GetThoughtFromInspiration())
	thought.Wander(wg)
	wg.Wait()
	fmt.Println("Brainstorm session complete")
}
