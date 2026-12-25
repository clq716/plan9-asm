package calc

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "sve", Need: "sve", Fn: __sparseNeighbors32SVE}}
