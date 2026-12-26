package runtime

// Lfence is a load barrier: all loads of normal memory made before the call are
// observed before all loads and stores made after it. Unlike LFENCE it does not
// stop later instructions from executing early; use ISB to fence a counter read.
func Lfence()
