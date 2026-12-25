package bloom

import "plan9asm/arm64/internal/golden"

// Declared in the original's test files.

type Word uint32

type Block [8]Word

var hasAVX2 bool

var impls = []golden.Impl[portFn]{
	{Name: "generic", Enable: func() { hasAVX2 = false }, Fn: blockInsert},
	{Name: "avx2", Need: "avx2", Enable: func() { hasAVX2 = true }, Fn: blockInsert},
}
