package graph

import (
	"sync"
)

type RootNode struct {
	Hash     uint64 // will be 1 of the entries from the root
	RLE      string
	Period   int
	Hits     int // how many seeds we've seen end up here
	MinSteps int
	MaxSteps int
}

type SeedNode struct {
	Hash        uint64
	RLE         string
	RootHash    uint64
	StepsToRoot int
}

type Registry struct {
	mu    sync.Mutex
	Roots map[uint64]*RootNode
	Seeds []SeedNode
}

func NewRegistry() *Registry {
	return &Registry{
		Roots: make(map[uint64]*RootNode),
		Seeds: make([]SeedNode, 0, 100_000),
	}
}

func (reg *Registry) lockedRecordResult(seedHash uint64, seedRLE string, rootHash uint64, rootRLE string, period int, steps int) {
	rootNode, exists := reg.Roots[rootHash]
	if !exists {
		rootNode = &RootNode{
			Hash:     rootHash,
			RLE:      rootRLE,
			Period:   period,
			MinSteps: steps,
			MaxSteps: steps,
		}
		reg.Roots[rootHash] = rootNode
	}

	rootNode.Hits++
	if steps < rootNode.MinSteps {
		rootNode.MinSteps = steps
	}
	if steps > rootNode.MaxSteps {
		rootNode.MaxSteps = steps
	}
	reg.Seeds = append(reg.Seeds, SeedNode{
		Hash:        seedHash,
		RLE:         seedRLE,
		RootHash:    rootHash,
		StepsToRoot: steps,
	})
}

func (reg *Registry) RecordResult(seedHash uint64, seedRLE string, rootHash uint64, rootRLE string, period int, steps int) {
	reg.mu.Lock()
	defer reg.mu.Unlock()

	reg.lockedRecordResult(seedHash, seedRLE, rootHash, rootRLE, period, steps)
}

func (reg *Registry) BatchRecordResult(results []SeedResult) {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	for _, res := range results {
		reg.lockedRecordResult(res.SeedHash, res.SeedRLE, res.RootHash, res.RootRLE, res.Period, res.StepsTaken)
	}
}
