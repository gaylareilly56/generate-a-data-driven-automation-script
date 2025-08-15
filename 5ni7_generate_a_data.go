package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"
)

// Script represents a single automation script
type Script struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Steps []Step `json:"steps"`
}

// Step represents a single step in an automation script
type Step struct {
	ID          int    `json:"id"`
	Action      string `json:"action"`
	WaitTime    int    `json:"wait_time"`
	Probability int    `json:"probability"`
}

// Simulator represents the data-driven automation script simulator
type Simulator struct {
	Scripts []Script `json:"scripts"`
}

// NewSimulator returns a new Simulator instance
func NewSimulator() *Simulator {
	return &Simulator{}
}

// AddScript adds a script to the simulator
func (s *Simulator) AddScript(script Script) {
	s.Scripts = append(s.Scripts, script)
}

// Run runs the simulator
func (s *Simulator) Run() {
	for _, script := range s.Scripts {
		fmt.Printf("Running script %s (ID: %d)\n", script.Name, script.ID)
		for _, step := range script.Steps {
			fmt.Printf("  Executing step %d: %s (wait time: %d, probability: %d)\n", step.ID, step.Action, step.WaitTime, step.Probability)
			time.Sleep(time.Duration(step.WaitTime) * time.Second)
			if rand.Intn(100) < step.Probability {
				fmt.Printf("    Step succeeded!\n")
			} else {
				fmt.Printf("    Step failed!\n")
			}
		}
	}
}

func main() {
	simulator := NewSimulator()

	script1 := Script{
		ID: 1,
		Name: "Script 1",
		Steps: []Step{
			{
				ID: 1,
				Action: "Click button",
				WaitTime: 2,
				Probability: 80,
			},
			{
				ID: 2,
				Action: "Fill form",
				WaitTime: 5,
				Probability: 90,
			},
		},
	}

	script2 := Script{
		ID: 2,
		Name: "Script 2",
		Steps: []Step{
			{
				ID: 3,
				Action: "Scroll down",
				WaitTime: 1,
				Probability: 70,
			},
			{
				ID: 4,
				Action: "Click link",
				WaitTime: 3,
				Probability: 85,
			},
		},
	}

	simulator.AddScript(script1)
	simulator.AddScript(script2)

	simulator.Run()
}