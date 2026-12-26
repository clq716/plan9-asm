package calc

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "sve", Need: "sve", Fn: __sparseNeighbors32SVE}}
