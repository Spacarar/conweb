package graph

import (
	"sync"
)

type Node struct {
	Hash        uint64
	NextHash    uint64
	RLE         string // only populated for seed nodes and root notes
	IsSeed      bool   // we started here at some point during random generation
	IsRoot      bool   // a periodic cycle OR a still-life node
	CyclePeriod int    // if root, still-life is period 1
}

type Registry struct {
	mu       sync.RWMutex // allow multiple go workers to handle the same registry safely
	Nodes    map[uint64]*Node
	InDegree map[uint64]int // how many times edges connect into the mapped node
}

func NewRegistry() *Registry {
	return &Registry{
		Nodes:    make(map[uint64]*Node),
		InDegree: make(map[uint64]int),
	}
}

func (r *Registry) Exists(hash uint64) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, found := r.Nodes[hash]
	return found
}

// requires caller to lock for safety
func (r *Registry) lockedGetOrCreateNode(hash uint64) *Node {
	if node, exists := r.Nodes[hash]; exists {
		return node
	}
	node := &Node{Hash: hash}
	r.Nodes[hash] = node
	return node
}

// given a path with full RLE for start/end nodes as well as giving the length of the cycle (period)
func (r *Registry) AddTrajectory(path []uint64, seedRLE string, cyclePeriod int, terminalRLE string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(path) == 0 {
		return
	}

	// mark the seed and save it's RLE
	seedNode := r.lockedGetOrCreateNode(path[0])
	seedNode.IsSeed = true
	seedNode.RLE = seedRLE

	// if a cycle was found (period > 0) calculate path where cycle began so we can mark all of the nodes appropriately
	cycleStartIndex := -1
	if cyclePeriod > 0 {
		cycleStartIndex = (len(path) - 1) - cyclePeriod
	}

	// Wire up step-by-step edges from the path
	// intermediate nodes don't get RLE, they can be re-generated from the seed node
	for i := 0; i < len(path)-1; i++ {
		fromHash := path[i]
		toHash := path[i+1]

		fromNode := r.lockedGetOrCreateNode(fromHash)
		r.lockedGetOrCreateNode(toHash)

		// only update the fromNode -> toNode link with inDegree++ if the fromNode didn't already map it
		if fromNode.NextHash == 0 {
			fromNode.NextHash = toHash
			r.InDegree[toHash]++
		}

		if cycleStartIndex >= 0 && i >= cycleStartIndex {
			fromNode.IsRoot = true
			fromNode.CyclePeriod = cyclePeriod
			if i == cycleStartIndex && fromNode.RLE == "" {
				fromNode.RLE = terminalRLE
			}
		}
	}
}
