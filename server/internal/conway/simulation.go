package conway

// package 2 boards and step logic in "simulation"
// this enables fast pointer-swapping of the 2 boards
type Simulation struct {
	current *Board
	next    *Board
}

func NewSimulation(density float64) *Simulation {
	sim := &Simulation{
		current: NewRandomBoard(density),
		next:    &Board{},
	}
	return sim
}

func (sim *Simulation) Current() *Board {
	return sim.current
}

func (sim *Simulation) Step() {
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
}
