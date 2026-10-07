package store

type RootRecord struct {
	Hash     uint64
	RLE      string
	Period   int
	Hits     int
	MinSteps int
	MaxSteps int
}

type SeedRecord struct {
	Hash        uint64
	RLE         string
	RootHash    uint64
	StepsToRoot int
}

type RootQueryOptions struct {
	MinPeriod int `form:"min_period"`
	MinHits   int `form:"min_hits"`
	Limit     int `form:"limit"`
	Offset    int `form:"offset"`
}
