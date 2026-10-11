package main

import (
	"context"
	"fmt"
	"log"

	"conweb/internal/store"
)

func main() {
	ctx := context.Background()
	db, err := store.Open("conweb.db")
	if err != nil {
		log.Fatalf("Failed to initialize store: %v", err)
	}
	defer db.Close()

	fmt.Println("Dropping indexes before pruning...")
	// dropping indexes before the pruning speeds up the task. recreate them after for fastest turnaround
	if err := db.DropIndexes(ctx); err != nil {
		log.Fatalf("Failed to drop indexes: %v", err)
	}

	fmt.Println("Pruning")
	numRemoved, err := db.CleanBoringRoots(ctx)
	if err != nil {
		log.Fatalf("Failed to prune db: %v", err)
	}
	fmt.Printf("Done Pruning %d roots", numRemoved)

	fmt.Println("Recreating indexes...")
	if err := db.CreateIndexes(ctx); err != nil {
		log.Fatalf("Failed to recreate indexes: %v", err)
	}
	fmt.Println("All done!")
}
