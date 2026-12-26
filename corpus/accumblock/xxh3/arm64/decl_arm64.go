package xxh3

import "unsafe"

type u64 = uint64

// accumBlockNEON adds one block of 1024 bytes of data to the eight XXH3 accumulators:
// stripe n (64 bytes) of a block is added under key[8n:8n+64], and every block,
// the last one included, ends with a scramble under key[128:192].
//
// It reads 1024 bytes of data and 192 bytes of key without alignment
// requirements. acc is updated in place and must not overlap data or key.
//
//go:noescape
func accumBlockNEON(acc *[8]u64, data, key unsafe.Pointer)
