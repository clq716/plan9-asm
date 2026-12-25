package sync

// addrOfSpinning returns the address of runtime.sched.nmspinning. The offset in
// the assembly holds for the schedt layout of Go 1.26 (checked with 1.26.10) and
// must be checked again for every other Go version.
func addrOfSpinning() *int32
