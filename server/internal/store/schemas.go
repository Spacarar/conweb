package store

import (
	"fmt"
	"strconv"
	"strings"
)

// HexHash is a uint64 that marshals to/from a fixed-width 16-char hex string in JSON
type HexHash uint64

func (h HexHash) String() string {
	return fmt.Sprintf("%016x", uint64(h))
}

func (h HexHash) MarshalJSON() ([]byte, error) {
	return fmt.Appendf(nil, `"%016x"`, uint64(h)), nil
}

func (h *HexHash) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	val, err := strconv.ParseUint(s, 16, 64)
	if err != nil {
		return err
	}
	*h = HexHash(val)
	return nil
}

type RootRecord struct {
	Hash     HexHash `json:"hash"`
	RLE      string  `json:"rle"`
	Period   int     `json:"period"`
	Hits     int     `json:"hits"`
	MinSteps int     `json:"minSteps"`
	MaxSteps int     `json:"maxSteps"`
}

type SeedRecord struct {
	Hash        HexHash `json:"hash"`
	RLE         string  `json:"rle"`
	RootHash    HexHash `json:"rootHash,omitempty"`
	StepsToRoot int     `json:"stepsToRoot"`
}

type RootQueryOptions struct {
	Hash      string `form:"hash"` // Query by exact hex hash (e.g. ?hash=01a2b3c4...)
	MinPeriod int    `form:"min_period"`
	MinHits   int    `form:"min_hits"`
	Limit     int    `form:"limit"`
	Offset    int    `form:"offset"`
	Cursor    string `form:"cursor"`
}

type RootSeeds struct {
	Root  RootRecord   `json:"root"`
	Seeds []SeedRecord `json:"seeds"`
}

// like querying for a single root
type DataResponse[T any] struct {
	Result T `json:"result"`
}

// like querying for the list of roots
type PaginatedResponse[T any] struct {
	Result  []T    `json:"result"`
	HasMore bool   `json:"hasMore"`
	Cursor  string `json:"cursor,omitempty"`
}
