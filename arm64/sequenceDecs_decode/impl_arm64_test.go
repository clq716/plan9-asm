package zstd

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "scalar", Fn: sequenceDecs_decode}}
