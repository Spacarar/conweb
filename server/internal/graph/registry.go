package graph

import (
	"sync"
)

type Node struct {
	Hash        uint64
	RLE         string // only populated for seed nodes and root notes
	IsSeed      bool   // we started here at some point during random generation
	IsRoot      bool   // a periodic cycle OR a still-life node
	CyclePeriod int    // if root, still-life is period 1
}

type Edge struct {
	FromHash uint64
	ToHash   uint64
	Distance int
}

type Registry struct {
	mu       sync.RWMutex // allow multiple go workers to handle the same registry safely
	Nodes    map[uint64]*Node
	InDegree map[uint64]int // how many times edges connect into the mapped node
	Edges    []Edge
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
	seedHash := path[0]
	seedNode := r.lockedGetOrCreateNode(seedHash)
	seedNode.IsSeed = true
	seedNode.RLE = seedRLE

	// Wire up step-by-step edges from the path
	// intermediate nodes don't get RLE, they can be re-generated from the seed node
	for i := 0; i < len(path)-1; i++ {
		from := path[i]
		to := path[i+1]

		r.lockedGetOrCreateNode(from)
		r.lockedGetOrCreateNode(to)

		r.Edges = append(r.Edges, Edge{
			FromHash: from,
			ToHash:   to,
			Distance: 1,
		})
		r.InDegree[to]++
	}

	// Mark the Terminal / Root Node if it closed a cycle
	lastHash := path[len(path)-1]
	lastNode := r.lockedGetOrCreateNode(lastHash)

	// FIXME do we ever actually call this path with 0? even still life is a 1
	if cyclePeriod > 0 {
		lastNode.IsRoot = true
		lastNode.CyclePeriod = cyclePeriod
		lastNode.RLE = terminalRLE
	}
}
