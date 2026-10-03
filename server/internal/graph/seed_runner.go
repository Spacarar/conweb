package graph

import (
	"conweb/internal/config"
	"conweb/internal/conway"
	"fmt"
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
func RunSeed(seedIdx int, reg *Registry) SeedResult {
	sim := conway.NewSimulation(config.SeedDensity)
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

	for step := 1; step <= config.MaxSteps; step++ {
		result.StepsTaken = step
		nextBoard := sim.Step()
		nextHash := nextBoard.Hash()

		// was this hash already found in the registry
		if reg.Exists(nextHash) {
			trajectory = append(trajectory, nextHash)
			result.Merged = true
			break
		}

		// was this hash already in our current seed: calculate loop
		if loopStartStep, found := orderInSeed[nextHash]; found {
			result.Period = step - loopStartStep
			result.TerminalRLE = nextBoard.ToRLE()
			trajectory = append(trajectory, nextHash)
			break
		}

		// nothing found yet
		orderInSeed[nextHash] = step
		trajectory = append(trajectory, nextHash)
		current = nextBoard
	}

	result.Trajectory = trajectory

	reg.AddTrajectory(result.Trajectory, result.SeedRLE, result.Period, result.TerminalRLE)
	return result
}

// light wrapper around runseed for some logging mostly
// probably remove once we introduce persistent storage + a viewer client
func RunSeedWithWorker(workerID int, seedIdx int, reg *Registry) int {
	res := RunSeed(seedIdx, reg)
	// Log outcomes
	if res.Merged {
		fmt.Printf("[Worker %d] Seed %d: Merged at step %d\n", workerID, res.SeedIdx, res.StepsTaken)
	} else if res.Period > 0 {
		// fmt.Printf("[Worker %d] Seed %d: Found root (Step: %d, Period: %d)\n",
		// workerID, res.SeedIdx, res.StepsTaken, res.Period)
		if res.Period > 2 {
			fmt.Printf("\nHigher period pattern (Period %d):\n%s\n\n", res.Period, res.TerminalRLE)
		}
	}

	return res.StepsTaken
}
