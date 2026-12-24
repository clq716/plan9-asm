package xxh3

import "unsafe"

//go:noescape
func accumAVX2(acc *[8]u64, data, key unsafe.Pointer, len u64)
