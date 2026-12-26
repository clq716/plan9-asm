package kernel

// getg returns the address of the runtime.g of the calling goroutine. The runtime
// gives the same g to another goroutine once this one has ended.
//
//go:nosplit
func getg() uintptr
