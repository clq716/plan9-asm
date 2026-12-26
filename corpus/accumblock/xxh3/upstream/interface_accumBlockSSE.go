package xxh3

import "unsafe"

//go:noescape
func accumBlockSSE(acc *[8]u64, data, key unsafe.Pointer)
