package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"conweb/internal/config"
	"conweb/internal/conway"
	"conweb/internal/store"
)

func main() {
	ctx := context.Background()
	db, err := store.Open("conweb.db")
	if err != nil {
		log.Fatalf("Failed to initialize store: %v", err)
	}

	runSeeds := config.RunSeeds
	if len(os.Args) > 1 {
		runSeeds, err = strconv.Atoi(os.Args[1])
		if err != nil {
			runSeeds = config.RunSeeds
		}
	}

	// dropping these indexes if they're there gives us a little speed
	// becomes more meaningful as database grows in size
	// the api cmd will restore them so we will pick and choose based on context
	if err := db.DropIndexes(ctx); err != nil {
		log.Fatalf("Failed to drop indexes: %v", err)
	}
	defer db.Close()

	numWorkers := runtime.NumCPU() - 2
	// numWorkers := 1

	fmt.Printf("Starting Conweb on %d seeds across %d CPU workers (Max steps: %d)...\n", runSeeds, numWorkers, config.MaxSteps)
	startTime := time.Now()

	// Channel for distributing work
	jobs := make(chan int, runSeeds)
	batches := make(chan []conway.SeedResult, 128)
	var workerWg sync.WaitGroup
	var writerWg sync.WaitGroup

	var totalGenerations atomic.Uint64

	// Start single DB writer goroutine
	writerWg.Add(1)
	go func() {
		defer writerWg.Done()
		for batch := range batches {
			if err := db.RecordBatch(ctx, batch); err != nil {
				log.Printf("Error recording batch: %v", err)
			}
		}
	}()

	// Start simulation workers
	for w := 0; w < numWorkers; w++ {
		workerWg.Add(1)
		go func() {
			defer workerWg.Done()
			seenBuffer := make(map[uint64]int, 8192)
			batch := make([]conway.SeedResult, 0, config.BatchSize)

			for range jobs {
				clear(seenBuffer)

				res := conway.RunSeed(seenBuffer)
				totalGenerations.Add(uint64(res.StepsTaken))

				batch = append(batch, res)

				if len(batch) >= config.BatchSize {
					// Send a copy to the writer and re-allocate buffer to prevent data races
					flush := make([]conway.SeedResult, len(batch))
					copy(flush, batch)
					batches <- flush
					batch = batch[:0]
				}
			}

			if len(batch) > 0 {
				flush := make([]conway.SeedResult, len(batch))
				copy(flush, batch)
				batches <- flush
			}
		}()
	}

	// Feed seed jobs
	for seedIdx := 0; seedIdx < runSeeds; seedIdx++ {
		jobs <- seedIdx
	}
	close(jobs)

	// Wait for workers to finish, then close batch channel
	workerWg.Wait()
	close(batches)

	fmt.Println("Done calculating all seeds")
	gens := totalGenerations.Load()
	genTime := time.Since(startTime)
	rate := float64(gens) / genTime.Seconds()
	rateWorker := rate / float64(numWorkers)
	fmt.Printf("Total Steps Evaluated: %d (%.0f steps/sec, %.0f steps/sec/worker)\n", gens, rate, rateWorker)
	fmt.Println("Waiting for writer group")
	// Wait for writer to finish flushing to disk
	writerWg.Wait()

	rootsCount, seedsCount, err := db.Stats(ctx)
	if err != nil {
		log.Printf("Failed to get DB stats: %v", err)
	}

	totalTime := time.Since(startTime)
	writeTime := totalTime - genTime
	fmt.Printf("Total time: %s (%s working,  %s writing)\n", totalTime.Round(time.Millisecond*10), genTime.Round(time.Millisecond), writeTime.Round(time.Millisecond))
	fmt.Printf("Unique Roots in DB: %d\n", rootsCount)
	fmt.Printf("Total Seeds in DB: %d\n", seedsCount)
}
