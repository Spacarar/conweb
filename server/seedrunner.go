package main

import (
	"conweb/internal/conway"
	"conweb/internal/graph"
)

// SeedResult packages everything calculated by a single seed run
type SeedResult struct {
	SeedIdx     int
	Trajectory  []uint64
	SeedRLE     string
	Period      int
	TerminalRLE string
	StepsTaken  int
	Merged      bool
}

// runSeed handles simulating a single board until it loops, merges, or caps out
func runSeed(seedIdx int, maxSteps int, reg *graph.Registry) SeedResult {
	sim := conway.NewSimulation(0.28)
	seedRLE := sim.GetRLE()

	var trajectory []uint64
	orderInSeed := make(map[uint64]int) // hash -> step index

	current := sim.Current()
	currentHash := current.Hash()

	trajectory = append(trajectory, currentHash)
	orderInSeed[currentHash] = 0

	result := SeedResult{
		SeedIdx: seedIdx,
		SeedRLE: seedRLE,
	}

	for step := 1; step <= maxSteps; step++ {
		result.StepsTaken = step
		nextBoard := sim.Step()
		nextHash := nextBoard.Hash()

		// 1. Did we merge into the global universe?
		if reg.Exists(nextHash) {
			trajectory = append(trajectory, nextHash)
			result.Merged = true
			break
		}

		// 2. Did we loop on ourselves?
		if loopStartStep, found := orderInSeed[nextHash]; found {
			result.Period = step - loopStartStep
			result.TerminalRLE = nextBoard.ToRLE()
			trajectory = append(trajectory, nextHash)
			break
		}

		// 3. Keep marching forward
		orderInSeed[nextHash] = step
		trajectory = append(trajectory, nextHash)
		current = nextBoard
	}

	result.Trajectory = trajectory
	return result
}
