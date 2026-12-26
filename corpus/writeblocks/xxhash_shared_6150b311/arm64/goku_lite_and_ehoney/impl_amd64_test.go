//go:build plan9_record

package xxhash

import "plan9asm/internal/golden"

// Declared in the original's test files.

type Digest struct{ v1, v2, v3, v4 uint64 }

var prime1v uint64 = 0x9E3779B185EBCA87

var prime2v uint64 = 0xC2B2AE3D27D4EB4F

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: writeBlocks},
}
