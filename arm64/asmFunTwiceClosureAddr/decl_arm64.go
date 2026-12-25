package main

// asmFunTwiceClosureBody stands in for the assembly function of the same name,
// whose port is in arm64/asmFunTwiceClosureBody. Remove it when both are used
// together.
func asmFunTwiceClosureBody() { bodyCalls++ }

var bodyCalls int

// asmFunTwiceClosureAddr returns the entry address of asmFunTwiceClosureBody. For
// an assembly function this is the function itself; for a Go function it is the
// ABI0 wrapper, not the address that a Go func value holds.
func asmFunTwiceClosureAddr() uintptr
