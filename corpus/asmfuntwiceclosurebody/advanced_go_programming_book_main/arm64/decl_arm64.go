package main

import "unsafe"

// FunTwiceClosure is the closure object of asmFunTwiceClosureBody: the code
// address, which Go expects first, and the captured variable.
type FunTwiceClosure struct {
	F uintptr
	X int
}

// NewTwiceFunClosure returns a func that doubles the captured x at every call and
// returns the new value.
func NewTwiceFunClosure(x int) func() int {
	return ptrToFunc(unsafe.Pointer(&FunTwiceClosure{F: asmFunTwiceClosureAddr(), X: x}))
}

// asmFunTwiceClosureBody doubles the X of its FunTwiceClosure and returns the new
// value, wrapping around on overflow; it is not atomic. Never call it by name: it
// finds the object in the closure register, which only the call of a func value
// sets, and returns the result in R0 only.
func asmFunTwiceClosureBody() int

// asmFunTwiceClosureAddr returns the entry address of asmFunTwiceClosureBody.
func asmFunTwiceClosureAddr() uintptr

// ptrToFunc returns p, a pointer to a closure object, as a func value.
func ptrToFunc(p unsafe.Pointer) func() int
