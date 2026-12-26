package xxh3

import "unsafe"

//go:noescape
func accumBlocksSSE(acc *[8]u64, data, key unsafe.Pointer, blocks u64)
