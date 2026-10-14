package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"conweb/internal/store"
	"conweb/internal/utils"
)

func main() {
	ctx := context.Background()
	db, err := store.Open("conweb.db")
	if err != nil {
		log.Fatalf("Failed to initialize store: %v", err)
	}
	defer db.Close()

	minHits := utils.GetOSArgAsNum(os.Args, 1, 1)
	minPeriod := utils.GetOSArgAsNum(os.Args, 2, 2)
	fmt.Printf("Pruning data with hits <= %d and period <= %d\n", minHits, minPeriod)
	numRemoved, err := db.CleanBoringRoots(ctx, minHits, minPeriod)
	if err != nil {
		log.Fatalf("Failed to prune db: %v", err)
	}
	fmt.Printf("Done Pruning %d roots\n", numRemoved)
}
