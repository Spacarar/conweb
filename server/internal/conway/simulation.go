package conway

// package 2 boards and step logic in "simulation"
// this enables fast pointer-swapping of the 2 boards
type Simulation struct {
	current *Board
	next    *Board
}

func NewSimulation() *Simulation {
	sim := &Simulation{
		current: &Board{},
		next:    &Board{},
	}
	return sim
}

func (sim *Simulation) FillRandom (density float64) {
	sim.current.FillRandom(density)
}

func (sim *Simulation) Current() *Board {
	return sim.current
}

// traditional step logic for conways game of life looking at each cell
// would work with smaller boards than 64 (still needs 2-power for toroidal board logic in board.go)
func (sim *Simulation) SlowStep() *Board {
	clear(sim.next.Data[:])
	curr := sim.current
	next := sim.next

	for y := 0; y < Size; y++ {
		for x := 0; x < Size; x++ {
			neighbors := 0
			// count 8 neighbors
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if dx == 0 && dy == 0 {
						continue // self-cell
					}
					if curr.Get(x+dx, y+dy) {
						neighbors++
					}
				}
			}
			isAlive := curr.Get(x, y)
			if isAlive && (neighbors == 2 || neighbors == 3) {
				next.Set(x, y, true)
			} else if !isAlive && neighbors == 3 {
				next.Set(x, y, true)
			}
		}
	}

	// pointer swap, we've setup next, it's now current
	sim.current, sim.next = sim.next, sim.current

	// return this so we don't have to spend 2 lines asking for the new board immediately after
	return sim.current
}

// fast bitboard logic
// must be a multiple of 64 and power of 2
// e.g. 64, 128, 256, 512, 1024
func (sim *Simulation) Step() *Board {
	curr := sim.current
	next := sim.next

	// in our bitboard, bit 0 is column 0 (left) and bit 63 is column 63 (right)
	// - moving left means looking at the left (bit - 1) which requires shifting right >> 1
	// - moving right means looking at the right (bit + 1) which requires shifting left << 1
	for y := 0; y < Size; y++ {
		// toroidal y-wrapping
		yUp := (y - 1 + Size) & (Size - 1)
		yDown := (y + 1) & (Size - 1)

		// line up the 3 y "words"
		rowStart := y * WordsPerRow
		rowUpStart := yUp * WordsPerRow
		rowDownStart := yDown * WordsPerRow

		// now X is words instead of bits
		for w := 0; w < WordsPerRow; w++ {
			// Toroidal X word wrap (for words in the same row)
			wLeft := (w - 1 + WordsPerRow) % WordsPerRow
			wRight := (w + 1) % WordsPerRow

			// Fetch 3x3 words (Top, Center, Bottom)
			cUp := curr.Data[rowUpStart+w]
			cMid := curr.Data[rowStart+w]
			cDown := curr.Data[rowDownStart+w]

			lUp := curr.Data[rowUpStart+wLeft]
			lMid := curr.Data[rowStart+wLeft]
			lDown := curr.Data[rowDownStart+wLeft]

			rUp := curr.Data[rowUpStart+wRight]
			rMid := curr.Data[rowStart+wRight]
			rDown := curr.Data[rowDownStart+wRight]

			// Construct 8 neighbor words using bitwise shifts and toroidal boundary stitching
			// Left neighbor (shift right by 1, taking bit 63 from the left neighbor word)
			nbLUp := (cUp >> 1) | (lUp << 63)
			nbLMid := (cMid >> 1) | (lMid << 63)
			nbLDown := (cDown >> 1) | (lDown << 63)

			// Right neighbor (shift left by 1, taking bit 0 from the right neighbor word)
			nbRUp := (cUp << 1) | (rUp >> 63)
			nbRMid := (cMid << 1) | (rMid >> 63)
			nbRDown := (cDown << 1) | (rDown >> 63)

			// Center vertical neighbors
			nbCUp := cUp
			nbCDown := cDown

			// -------------------------------------------------------------
			// PARALLEL FULL ADDER NETWORK (Adding 8 inputs into 64-bit sums)
			// -------------------------------------------------------------

			// Group 1: Add (nbLUp, nbCUp, nbRUp) -> sum (u1, u0)
			u0 := nbLUp ^ nbCUp ^ nbRUp
			u1 := (nbLUp & nbCUp) | (nbCUp & nbRUp) | (nbLUp & nbRUp)

			// Group 2: Add (nbLDown, nbCDown, nbRDown) -> sum (d1, d0)
			d0 := nbLDown ^ nbCDown ^ nbRDown
			d1 := (nbLDown & nbCDown) | (nbCDown & nbRDown) | (nbLDown & nbRDown)

			// Group 3: Add (nbLMid, nbRMid) -> sum (m1, m0) (Half adder)
			m0 := nbLMid ^ nbRMid
			m1 := nbLMid & nbRMid

			// Now add the 1s bits (u0, d0, m0) -> sum (ones_1, ones_0)
			ones0 := u0 ^ d0 ^ m0
			ones1 := (u0 & d0) | (d0 & m0) | (u0 & m0)

			// Now add all 2s bits (u1, d1, m1, ones1)
			// First add (u1, d1, m1) -> sum (twos_1, twos_0)
			t0 := u1 ^ d1 ^ m1
			t1 := (u1 & d1) | (d1 & m1) | (u1 & m1)

			// Combine (t0 + ones1) -> total 2s bit (sum2) and carry to 4s (carry2)
			sum1 := t0 ^ ones1
			carry2 := t0 & ones1

			// 4s bit (sum2): if t1 or carry2 is set, count is >= 4
			sum2 := t1 | carry2
			sum0 := ones0

			// Next state is alive IF:
			//   - Neighbors == 3: (sum2==0 && sum1==1 && sum0==1)
			//   - (Neighbors == 2 && Alive): (sum2==0 && sum1==1 && sum0==0 && cMid)
			count2 := ^sum2 & sum1 & ^sum0
			count3 := ^sum2 & sum1 & sum0

			nextWord := count3 | (count2 & cMid)
			next.Data[rowStart+w] = nextWord
		}
	}

	// Pointer swap
	sim.current, sim.next = sim.next, sim.current
	return sim.current
}

// helper funcs since we only ever interact with current grid these are shorter than sim.Current().XYZ()
func (sim *Simulation) GetRLE() string {
	return sim.current.ToRLE()
}

func (sim *Simulation) Clear() {
	sim.current.Clear()
}

func (sim *Simulation) GetHash() uint64 {
	return sim.current.Hash()
}

func (sim *Simulation) FromRLE(rle string) {
	sim.current.FromRLE(rle)
}
