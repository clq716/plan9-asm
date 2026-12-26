package main

import "unsafe"

// ptrToFunc returns p as a func value. p must be nil or point to a closure
// object, whose first word is the code address; it is not a code address itself.
func ptrToFunc(p unsafe.Pointer) func() int
