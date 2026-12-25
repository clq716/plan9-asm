package main

import "plan9asm/arm64/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "sse2", Fn: countNewlines}}
