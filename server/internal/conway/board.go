package conway

import (
	"math/rand"
	"unsafe"

	"github.com/cespare/xxhash/v2"
)

const (
	WordSize    = 64              // we're using uint64, so there are 64 bits per word
	Size        = 128             // should be divisible by WordSize (64 bits)
	WordsPerRow = Size / WordSize // given a grid of Size, how many 64 bit sections are there
	TotalWords  = Size * WordsPerRow
)

type Board struct {
	Data [TotalWords]uint64
}

// generate a random board with decimal percent density living cells
func NewRandomBoard(density float64) *Board {
	b := &Board{}
	for y := 0; y < Size; y++ {
		for x := 0; x < Size; x++ {
			if rand.Float64() < density {
				b.Set(x, y, true)
			}
		}
	}
	return b
}

func (b *Board) Get(x, y int) bool {
	/*
		Consider looking into bit operations if we know Size is a power of 2 here instead. it would be faster than %
		x &= (Size - 1)

		Futher consideration for bulk-neighbor computation is apparently possible
		- look up conway bitboard algorithms for details on how it could be possible to implement
	*/
	// Toroidal board wraps around
	x = ((x % Size) + Size) % Size
	y = ((y % Size) + Size) % Size

	rowStart := y * WordsPerRow
	wordIdx := rowStart + (x / WordSize)
	bitIdx := uint(x % WordSize)

	/*
		1 << bitIdx creates a uint with only the singular bit at the index set to 1
		e.g.
			1 << 0 => 0001
			1 << 2 => 0100
		when we take our uint64 and bitwise and it with this uint setup for the index, we can tell if that specific bit is 0 or 1
		the final result will either be all 0 or a power of 2 (matching 1 << bitIdx)
	*/
	return (b.Data[wordIdx] & (1 << bitIdx)) != 0
}

func (b *Board) Set(x, y int, alive bool) {
	// Toroidal board wraps around (see notes in Get for futher optimization)
	x = ((x % Size) + Size) % Size
	y = ((y % Size) + Size) % Size

	rowStart := y * WordsPerRow
	wordIdx := rowStart + (x / WordSize)
	bitIdx := uint(x % WordSize)

	if alive {
		// or on a single bit will ensure it's on no matter what it was before
		b.Data[wordIdx] |= (1 << bitIdx)
	} else {
		// &^ (bit-clear or I would think of it as "and not") will ensure that single bit from the righthand is always off in the lefthand
		b.Data[wordIdx] &^= (1 << bitIdx)
	}
}

// hash the entire board, using unsafe memory pointer (keep boards ~1000x1000 or less. if we want bigger boards there are better solutions to hash active bits or split it into smaller grids first)
func (b *Board) Hash() uint64 {
	// re-interpret the [TotalWords]uint64 board as a []byte slice without copying anything
	const totalBytes = TotalWords * 8

	// once again, this works until boards get too big to fit into cpu, then it's worth investigating into other solutions
	byteSlice := unsafe.Slice((*byte)(unsafe.Pointer(&b.Data[0])), totalBytes)
	return xxhash.Sum64(byteSlice)
}

// next generation stepping using toroidal conway rules
// see notes in Get function for possible optimizations in steps if board size is a power of 2
func (b *Board) Step() *Board {
	// next board starts empty, no need to "turn off" any cells, only turn on cells we need
	next := &Board{}
	for y := 0; y < Size; y++ {
		for x := 0; x < Size; x++ {
			neighbors := 0
			// count 8 neighbors
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if dx == 0 && dy == 0 {
						continue // self-cell
					}
					if b.Get(x+dx, y+dy) {
						neighbors++
					}
				}
			}
			isAlive := b.Get(x, y)
			if isAlive && (neighbors == 2 || neighbors == 3) {
				next.Set(x, y, true)
			} else if !isAlive && neighbors == 3 {
				next.Set(x, y, true)
			}
		}
	}
	return next
}
