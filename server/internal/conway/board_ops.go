package conway

import (
	"bytes"
	"math/bits"
	"unsafe"
)

// Shift returns a new Board shifted toroidally by (dx, dy).
// Works for any Size divisible by 64.
func (b *Board) Shift(dx, dy int) Board {
	var res Board
	dx = (dx%Size + Size) % Size
	dy = (dy%Size + Size) % Size

	wordShift := dx / WordSize
	bitShift := uint(dx % WordSize)

	for y := 0; y < Size; y++ {
		srcY := (y - dy + Size) % Size
		srcRowStart := srcY * WordsPerRow
		dstRowStart := y * WordsPerRow

		for w := 0; w < WordsPerRow; w++ {
			// Find source words that roll into word w
			srcW := (w - wordShift + WordsPerRow) % WordsPerRow
			srcWPrev := (srcW - 1 + WordsPerRow) % WordsPerRow

			val := b.Data[srcRowStart+srcW]

			if bitShift == 0 {
				res.Data[dstRowStart+w] = val
			} else {
				prevVal := b.Data[srcRowStart+srcWPrev]
				// Bit 0 is column 0 (moving right pushes bits up)
				shifted := (val << bitShift) | (prevVal >> (64 - bitShift))
				res.Data[dstRowStart+w] = shifted
			}
		}
	}
	return res
}

// FlipVertical mirrors the board vertically across the horizontal centerline.
func (b *Board) FlipVertical() Board {
	var res Board
	for y := 0; y < Size; y++ {
		srcY := Size - 1 - y
		srcStart := srcY * WordsPerRow
		dstStart := y * WordsPerRow
		copy(res.Data[dstStart:dstStart+WordsPerRow], b.Data[srcStart:srcStart+WordsPerRow])
	}
	return res
}

// FlipHorizontal mirrors the board horizontally.
func (b *Board) FlipHorizontal() Board {
	var res Board
	for y := 0; y < Size; y++ {
		rowStart := y * WordsPerRow
		for w := 0; w < WordsPerRow; w++ {
			// Mirror word position across the row
			srcW := WordsPerRow - 1 - w
			// Mirror individual bits within the 64-bit word
			res.Data[rowStart+w] = bits.Reverse64(b.Data[rowStart+srcW])
		}
	}
	return res
}

// Rotate90 rotates 90 degrees clockwise using sparse bit iteration.
// O(living_cells) makes this fast on settled roots regardless of grid size.
func (b *Board) Rotate90() Board {
	var res Board
	for y := 0; y < Size; y++ {
		rowStart := y * WordsPerRow
		for w := 0; w < WordsPerRow; w++ {
			word := b.Data[rowStart+w]
			colOffset := w * WordSize

			// Process only set bits
			for word != 0 {
				bit := bits.TrailingZeros64(word)
				x := colOffset + bit

				// Map (x, y) rotated 90 deg clockwise: (Size - 1 - y, x)
				res.Set(Size-1-y, x, true)

				// Clear lowest set bit
				word &= word - 1
			}
		}
	}
	return res
}

type Point struct {
	X, Y int
}

// ActiveCells returns coordinates of all live cells using fast bit-skipping.
func (b *Board) ActiveCells() []Point {
	var pts []Point
	for y := 0; y < Size; y++ {
		rowStart := y * WordsPerRow
		for w := 0; w < WordsPerRow; w++ {
			word := b.Data[rowStart+w]
			colOffset := w * WordSize
			for word != 0 {
				bit := bits.TrailingZeros64(word)
				pts = append(pts, Point{X: colOffset + bit, Y: y})
				word &= word - 1
			}
		}
	}
	return pts
}

// Compare returns -1 if a < b, 1 if a > b, 0 if equal.
func Compare(a, b *Board) int {
	aBytes := unsafe.Slice((*byte)(unsafe.Pointer(&a.Data[0])), TotalWords*8)
	bBytes := unsafe.Slice((*byte)(unsafe.Pointer(&b.Data[0])), TotalWords*8)
	return bytes.Compare(aBytes, bBytes)
}

// CanonicalForm returns the lexicographically minimum invariant under D4 and toroidal shift.
// when you arrange all the bits in a row to represent a value. there will be a step in the root AND an orientation
// that will represent a smallest possible value. We will use that as the canonical board
// so no matter which step or which orientation/translation we arrived we always can determine a "standard" way to represent that set of bits
func (b *Board) CanonicalForm() (canonical Board, canHash uint64) {
	// Identity
	rot0 := *b
	rot90 := rot0.Rotate90()
	rot180 := rot90.Rotate90()
	rot270 := rot180.Rotate90()

	orientations := [8]Board{
		rot0,
		rot90,
		rot180,
		rot270,
		rot0.FlipHorizontal(),
		rot90.FlipHorizontal(),
		rot180.FlipHorizontal(),
		rot270.FlipHorizontal(),
	}

	var minBoard Board
	first := true

	for i := 0; i < 8; i++ {
		active := orientations[i].ActiveCells()
		if len(active) == 0 {
			return *b, b.Hash() // Empty board
		}

		// Shift each active cell to (0, 0) as a candidate anchor
		for _, pt := range active {
			candidate := orientations[i].Shift(-pt.X, -pt.Y)
			if first || Compare(&candidate, &minBoard) < 0 {
				minBoard = candidate
				first = false
			}
		}
	}

	return minBoard, minBoard.Hash()
}
