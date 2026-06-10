package internal

import (
	"encoding/json"
	"math/rand"
	"os"
)

func GetThoughtFromInspiration() string {
	data, err := os.ReadFile("internal/data/thoughts.json")
	if err != nil {
		return "Is there food for thought?"
	}

	var thoughts []string
	if err := json.Unmarshal(data, &thoughts); err != nil || len(thoughts) == 0 {
		return "Or are the thoughts empty?"
	}

	return thoughts[rand.Intn(len(thoughts))]
}
