package vecmath

import (
	"plan9asm/arm64/internal/golden"
	"plan9asm/arm64/squaredDistance64AVX2/upstream"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "sve", Fn: squaredDistance64SVE}}

func init() { portOther = upstream.SquaredDistance64 }
