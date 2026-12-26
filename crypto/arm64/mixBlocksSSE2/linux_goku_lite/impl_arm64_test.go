package argon2

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon", Fn: mixBlocksNEON},
}
