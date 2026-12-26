package main

// LoopAdd returns the sum of v0+i*step for 0 <= i < cnt modulo 2^64, and 0 for
// cnt <= 0. The time does not depend on cnt.
//
//go:noescape
func LoopAdd(cnt, v0, step int) int
