package conway

// acts as the next step up from "simulation"
// board (single state) -> simulation (stepping states) -> seed runner (complete lifecycle)

import (
	"conweb/internal/config"
	"math/rand"
)

// SeedResult packages everything calculated by a single seed run
type SeedResult struct {
	SeedHash   uint64
	SeedRLE    string
	Period     int
	RootHash   uint64
	RootRLE    string
	StepsTaken int
}

func RunSeed(seen map[uint64]int) SeedResult {
	sim := NewSimulation()
	// Intn returns [0, n) so add 1
	minD := int(config.MinDensity * 100)
	maxD := int(config.MaxDensity * 100)
	density := float64(rand.Intn((maxD-minD)+1)+minD) / float64(100)
	sim.FillRandom(density)
	seedHash := sim.GetHash()
	seedRLE := sim.GetRLE()

	seen[seedHash] = 0

	result := SeedResult{
		SeedHash: seedHash,
		SeedRLE:  seedRLE,
	}

	for step := 1; step <= config.MaxSteps; step++ {
		nextBoard := sim.Step()
		nextHash := nextBoard.Hash()

		// was this hash already in our current seed: calculate loop
		if loopStartStep, found := seen[nextHash]; found {
			result.StepsTaken = step
			result.Period = step - loopStartStep
			// we saw this exact hash in our current seed (found root)
			// now we will find a "standard" way to represent it and save that
			// if we saw this root in any translation/rotation/reflection it will always calculate to the same canonical form
			canBoard, canHash := nextBoard.CanonicalForm()
			result.RootHash = canHash
			result.RootRLE = canBoard.ToRLE()
			return result
		}

		// nothing found yet
		seen[nextHash] = step
	}

	// hit max steps
	result.StepsTaken = config.MaxSteps
	result.RootHash = sim.GetHash()
	result.RootRLE = sim.GetRLE()
	result.Period = -1 // we can flag this as unresolved
	return result
}
