package qsort

// insertionsort256NoSwap sorts data in ascending order. Items compare as unsigned
// numbers with the first field most significant. base and swap are ignored.
//
// The time grows with the square of len(data); it is meant for up to 16 items.
//
//go:noescape
func insertionsort256NoSwap(data []struct {
	a uint64
	b uint64
	c uint64
	d uint64
}, base int, swap func(int, int))
