package xxh3

import "unsafe"

type u64 = uint64

// accumBlocksNEON adds blocks blocks of 1024 bytes of data to the eight XXH3 accumulators:
// stripe n (64 bytes) of a block is added under key[8n:8n+64], and every block,
// the last one included, ends with a scramble under key[128:192].
//
// It reads 1024*blocks bytes of data and 192 bytes of key without alignment
// requirements. acc is updated in place and must not overlap data or key.
// blocks must be at least 1, as in the original.
//
//go:noescape
func accumBlocksNEON(acc *[8]u64, data, key unsafe.Pointer, blocks u64)
