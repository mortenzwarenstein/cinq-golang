package internal

import (
	"fmt"
	"math/rand"
	"time"
)

/** import (
	"fmt"
	"math/rand"
	"strings"
	"sync"
)
*/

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

func (t *Thought) Spark() {
	if !t.WillStick() {
		fmt.Printf("\"%s\" (faded)\n", t.Subject)
		return
	}

	time.Sleep(t.Lifespan)
	fmt.Printf("\"%s\" (sparked)\n", t.Subject)
}

func (t *Thought) WillStick() bool {
	return !t.Forgettable && t.Intensity > 0 && t.Lifespan > 0
}
