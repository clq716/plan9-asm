package main

import "unsafe"

// getg returns the address of the runtime.g of the calling goroutine. The runtime
// gives the same g to another goroutine once this one has ended.
func getg() unsafe.Pointer
