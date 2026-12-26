package target

//go:noescape
func rt_sigaction(sig uintptr, new, old *sigactiont, size uintptr) int32
