package main

import "plan9asm/internal/golden"

var impls = []golden.Impl[portFn]{{Name: "sve", Need: "sve", Fn: countNewlines}}
