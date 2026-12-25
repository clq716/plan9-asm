package parquet

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{
	{Name: "neon+sve", Need: "sve", Fn: broadcastRangeInt32SVE},
}
