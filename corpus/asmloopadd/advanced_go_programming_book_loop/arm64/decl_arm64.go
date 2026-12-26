package loop

// AsmLoopAdd returns v0 + max(cnt, 0)*step modulo 2^64. The time does not depend
// on cnt.
//
//go:noescape
func AsmLoopAdd(cnt, v0, step int) int
