package runtime

//go:noescape
func sched_getaffinity(pid, len uintptr, buf *byte) int32
