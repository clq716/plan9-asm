package xxh3

import "unsafe"

//go:noescape
func accumBlockAVX512(acc *[8]u64, data, key unsafe.Pointer)
