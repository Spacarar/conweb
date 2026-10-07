package conway

import (
	"fmt"
	"strings"
	"unicode"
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

func (b *Board) FromRLE(rle string) {
	b.Clear()

	lines := strings.Split(rle, "\n")
	var clean strings.Builder
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") || strings.HasPrefix(line, "x") {
			continue // skip comments and header
		}
		clean.WriteString(line)
	}

	runStr := clean.String()
	x, y := 0, 0
	count := 0

	for i := 0; i < len(runStr); i++ {
		ch := rune(runStr[i])

		if unicode.IsDigit(ch) {
			count = count*10 + int(ch-'0')
		} else if ch == 'b' || ch == 'o' {
			run := 1
			if count > 0 {
				run = count
			}
			if ch == 'o' {
				for r := 0; r < run; r++ {
					b.Set(x+r, y, true)
				}
			}
			x += run
			count = 0
		} else if ch == '$' {
			run := 1
			if count > 0 {
				run = count
			}
			y += run
			x = 0
			count = 0
		} else if ch == '!' {
			break
		}
	}
}
