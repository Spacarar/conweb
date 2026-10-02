package conway

import (
	"fmt"
	"strings"
)

// standard Conway's runtime length encoding
func (b *Board) ToRLE() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("x = %d, y = %d, rule = B3/S23\n", Size, Size))

	for y := 0; y < Size; y++ {
		runLength := 0
		var runState bool

		for x := 0; x < Size; x++ {
			state := b.Get(x, y)
			if x == 0 {
				runState = state
				runLength = 1
			} else if state == runState {
				runLength++
			} else {
				encodeRun(&sb, runLength, runState)
				runState = state
				runLength = 1
			}
		}
		// Write remainder of the row
		encodeRun(&sb, runLength, runState)
		sb.WriteString("$") // End of row delimiter
	}
	sb.WriteString("!") // End of pattern delimiter
	return sb.String()
}

func encodeRun(sb *strings.Builder, length int, alive bool) {
	char := "b" // dead
	if alive {
		char = "o" // alive
	}
	if length == 1 {
		sb.WriteString(char)
	} else if length > 1 {
		sb.WriteString(fmt.Sprintf("%d%s", length, char))
	}
}
