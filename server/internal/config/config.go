package config

const (
	BoardSize   = 128   // must be a power of 2 >= 64 and divisible by 64
	RunSeeds    = 50000 // how many starting points will we run
	MaxSteps    = 100_000
	SeedDensity = 0.28 // we might want to consider having a random range here instead
	BatchSize   = 1000 // worker flush to registry batch size
)
