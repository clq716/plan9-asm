package f32

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "sve", Fn: AxpyUnitaryTo}}
