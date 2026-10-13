package config

const (
	BoardSize  = 64      // must be a power of 2 >= 64 and divisible by 64
	RunSeeds   = 100_000 // default seeds to run with runner, can pass as first arg
	MaxSteps   = 100_000
	MinDensity = 0.05
	MaxDensity = 0.8
	BatchSize  = 500 // worker flush to registry batch size
)
