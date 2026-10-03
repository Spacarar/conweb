package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"conweb/internal/config"
	"conweb/internal/graph"
)

func main() {
	reg := graph.NewRegistry()
	numWorkers := runtime.NumCPU() - 2

	fmt.Printf("Starting Conweb on %d seeds across %d CPU workers (Max steps: %d)...\n",
		config.RunSeeds, numWorkers, config.MaxSteps)
	startTime := time.Now()

	// Channel for distributing work
	jobs := make(chan int, config.RunSeeds)
	var wg sync.WaitGroup
	var totalGenerations atomic.Uint64

	// Launch worker pool
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for seedIdx := range jobs {
				stepsTaken := graph.RunSeedWithWorker(workerID, seedIdx, reg)
				totalGenerations.Add(uint64(stepsTaken))
			}
		}(w)
	}

	// Feed all the seed indices to the workers
	for seedIdx := 0; seedIdx < config.RunSeeds; seedIdx++ {
		jobs <- seedIdx
	}
	close(jobs)

	// Wait for all workers to finish
	wg.Wait()
	elapsed := time.Since(startTime)

	gens := totalGenerations.Load()
	rate := float64(gens) / elapsed.Seconds()

	fmt.Printf("\nDone in %s!\n", elapsed)
	fmt.Printf("Total Steps Evaluated: %d (%.0f steps/sec)\n", gens, rate)
	fmt.Printf("Total unique states mapped: %d, Total Edges: %d\n", len(reg.Nodes), len(reg.Edges))
}
