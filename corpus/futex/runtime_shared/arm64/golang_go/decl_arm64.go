package target

import "unsafe"

type timespec struct {
	Sec  int64
	Nsec int64
}

//go:noescape
func futex(addr unsafe.Pointer, op int32, val uint32, ts *timespec, addr2 unsafe.Pointer, val3 uint32) int32
