package check

import "time"

func dczid() uint64

// ZVA returns the number of bytes that DC ZVA clears, 0 if it is not allowed.
func ZVA() int {
	d := dczid()
	if d&16 != 0 {
		return 0
	}
	return 4 << (d & 15)
}

//go:noescape
func addChain(n int)

// clockGHz times a chain of dependent additions, one cycle each.
func clockGHz() float64 {
	const n = 100
	best := time.Hour
	for i := 0; i < 5; i++ {
		t := time.Now()
		addChain(n)
		best = min(best, time.Since(t))
	}
	return n * 100 / float64(best)
}
