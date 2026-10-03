package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"conweb/internal/graph"
)

func main() {
	reg := graph.NewRegistry()
	numSeeds := 500
	maxStepsPerSeed := 100_000
	numWorkers := runtime.NumCPU() - 2

	fmt.Printf("Starting Conweb on %d seeds across %d CPU workers (Max steps: %d)...\n",
		numSeeds, numWorkers, maxStepsPerSeed)
	startTime := time.Now()

	// Channel for distributing work
	jobs := make(chan int, numSeeds)
	var wg sync.WaitGroup
	var totalGenerations atomic.Uint64

	// Launch worker pool
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for seedIdx := range jobs {
				// Run the seed simulation
				res := runSeed(seedIdx, maxStepsPerSeed, reg)

				totalGenerations.Add(uint64(res.StepsTaken))

				// Commit to global registry
				reg.AddTrajectory(res.Trajectory, res.SeedRLE, res.Period, res.TerminalRLE)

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
			}
		}(w)
	}

	// Feed all the seed indices to the workers
	for seedIdx := 0; seedIdx < numSeeds; seedIdx++ {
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
