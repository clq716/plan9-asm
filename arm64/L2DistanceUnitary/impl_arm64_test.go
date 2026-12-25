package f64

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "sve", Fn: L2DistanceUnitary}}
