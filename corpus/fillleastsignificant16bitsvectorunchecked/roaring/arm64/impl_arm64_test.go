package roaring

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "asimd sve", Fn: fillLeastSignificant16bitsVectorUnchecked}}
