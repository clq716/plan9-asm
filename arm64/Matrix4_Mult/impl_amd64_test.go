package tetra3d

import "plan9asm/arm64/internal/golden"

// Declared in the original's test files.

type Matrix4 [4][4]float32

var impls = []golden.Impl[portFn]{
	{Name: "amd64", Fn: Matrix4_Mult},
}
