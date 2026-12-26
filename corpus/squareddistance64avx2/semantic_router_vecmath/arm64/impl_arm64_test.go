package vecmath

import (
	"plan9asm/internal/golden"
	"plan9asm/corpus/squareddistance64avx2/semantic_router_vecmath/arm64/upstream"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "sve", Fn: squaredDistance64SVE}}

func init() { portOther = upstream.SquaredDistance64 }
