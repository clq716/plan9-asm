package xxh3

import "unsafe"

//go:noescape
func accumBlocksAVX512(acc *[8]u64, data, key unsafe.Pointer, blocks u64)
