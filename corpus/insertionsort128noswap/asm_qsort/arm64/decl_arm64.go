package qsort

// insertionsort128NoSwap sorts data in ascending order. Items compare as unsigned
// numbers with the first field most significant. base and swap are ignored.
//
// The time grows with the square of len(data); it is meant for up to 32 items.
//
//go:noescape
func insertionsort128NoSwap(data []struct {
	hi uint64
	lo uint64
}, base int, swap func(int, int))
