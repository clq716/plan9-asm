package syswr

//go:noescape
func access(name *byte, mode int32) int32
