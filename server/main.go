package main

import (
	"fmt"
	"time"

	"conweb/internal/conway"
	"conweb/internal/graph"
)

func main() {
	reg := graph.NewRegistry()
	numSeeds := 500
	maxStepsPerSeed := 100_000

	fmt.Printf("Starting Conweb simulation on %d seeds. Max steps %d", numSeeds, maxStepsPerSeed)
	startTime := time.Now()

	// TODO: prefill the universe with a special node for the empty state could be useful to mark

	for seedIdx := 0; seedIdx < numSeeds; seedIdx++ {
		fmt.Printf("Seed %d Running:", seedIdx)
		sim := conway.NewSimulation(0.28)
		seedRLE := sim.GetRLE()

		var trajectory []uint64
		orderInSeed := make(map[uint64]int) // hash -> step index

		current := sim.Current()
		currentHash := current.Hash()

		trajectory = append(trajectory, currentHash)
		orderInSeed[currentHash] = 0

		period := 0 // this should only stay zero if we hit max steps without reaching the end

		var terminalRLE string

		for step := 1; step <= maxStepsPerSeed; step++ {
			nextBoard := sim.Step()
			nextHash := nextBoard.Hash()

			// the universe saw this hash already
			if reg.Exists(nextHash) {
				trajectory = append(trajectory, nextHash)
				fmt.Printf(" Merged with existing web at step %d\n", step)
				break
			}

			// we hit something within our current run: figure out the loop
			if loopStartStep, found := orderInSeed[nextHash]; found {
				period = step - loopStartStep
				terminalRLE = nextBoard.ToRLE()
				trajectory = append(trajectory, nextHash)
				fmt.Printf(" Found root on own seed (AtStep: %d Period: %d)\n", step, period)
				break
			}

			// nothing found yet
			orderInSeed[nextHash] = step
			trajectory = append(trajectory, nextHash)
			current = nextBoard
		}

		// done processing seed, commit trajectory to registry
		reg.AddTrajectory(trajectory, seedRLE, period, terminalRLE)
		if period > 2 {
			fmt.Printf("\n\n%s\n\n", terminalRLE)
		}
	}

	fmt.Printf("\nDone in %s! Total unique states mapped: %d, Total Edges %d\n", time.Since(startTime), len(reg.Nodes), len(reg.Edges))
}
