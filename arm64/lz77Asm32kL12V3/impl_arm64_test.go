package deflate

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "sve", Need: "sve crc32", Fn: lz77Asm32kL12V3},
}
