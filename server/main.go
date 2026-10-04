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
	// numWorkers :=  1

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
			// allocate the trajectory buffer once per-worker to stop the need for allocation every seed
			seenBuffer := make(map[uint64]int, 8192)
			batch := make([]graph.SeedResult, 0, config.BatchSize)

			for seedIdx := range jobs {
				clear(seenBuffer)

				res := graph.RunSeed(seedIdx, seenBuffer)
				totalGenerations.Add(uint64(res.StepsTaken))

				batch = append(batch, res)

				// flush when batch is full
				if len(batch) >= config.BatchSize {
					reg.BatchRecordResult(batch)
					batch = batch[:0] // reset length, keep capacity
				}
			}

			if len(batch) > 0 {
				reg.BatchRecordResult(batch)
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
	rateWorker := rate / float64(numWorkers)

	fmt.Printf("\nDone in %s!\n", elapsed)
	fmt.Printf("Total Steps Evaluated: %d (%.0f steps/sec, %.0f steps/sec/worker)\n", gens, rate, rateWorker)
	fmt.Printf("Unique Roots Discovered: %d\n", len(reg.Roots))
	fmt.Printf("Total Seeds: %d\n", len(reg.Seeds))
}
