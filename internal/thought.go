package internal

import (
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"
)

type Thought struct {
	Subject     string
	Intensity   int
	Forgettable bool
	Lifespan    time.Duration
}

func NewThought(subject string) *Thought {
	return &Thought{
		Subject:     subject,
		Intensity:   rand.Intn(9) + 1,
		Forgettable: rand.Intn(4) == 0,
		Lifespan:    time.Duration(rand.Intn(9)+1) * time.Second,
	}
}

func (t *Thought) Wander(wg *sync.WaitGroup) {
	const maxDepth = 3
	t.Spark(wg, maxDepth, 0)
}

func (t *Thought) Spark(wg *sync.WaitGroup, maxDepth int, currentDepth int) {
	defer wg.Done()

	indent := strings.Repeat("  ", currentDepth)

	if !t.WillStick() {
		fmt.Printf("%s\"%s\" (faded)\n", indent, t.Subject)
		return
	}

	if currentDepth < maxDepth {
		fmt.Printf("%s\"%s\" > spawned %d ideas\n", indent, t.Subject, t.Intensity)
		time.Sleep(t.Lifespan)
		thoughts := make([]*Thought, t.Intensity)
		var childWg sync.WaitGroup
		for i := range thoughts {
			thoughts[i] = NewThought(GetThoughtFromInspiration())
		}
		for _, thought := range thoughts {
			childWg.Add(1)
			go thought.Spark(&childWg, maxDepth, currentDepth+1)
		}
		childWg.Wait()
	} else {
		fmt.Printf("%s\"%s\" (sparked)\n", indent, t.Subject)
	}
}

func (t *Thought) WillStick() bool {
	return !t.Forgettable && t.Intensity > 0 && t.Lifespan > 0
}
