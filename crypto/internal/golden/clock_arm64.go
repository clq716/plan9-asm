package golden

import "time"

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
