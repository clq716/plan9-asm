package sync

// addrOfSpinning returns the address of runtime.sched plus 92, like the original.
// The original means runtime.sched.nmspinning, but has the offset of another Go
// version. In Go 1.26 nmspinning is at 116 (see corpus/addrofspinning/sync_shared/arm64/clash_legacy),
// so do not use the result with that version.
func addrOfSpinning() *int32
