package asm

// L2 returns the sum of (x[i]-y[i])^2 over len(x) elements.
// len(y) is not checked: y must be at least as long as x. The slices may overlap.
// The sum is grouped differently from amd64 and always uses fused
// multiply-add, so the last bits may differ from amd64. It needs a CPU with
// SVE.
//
//go:noescape
func L2(x []float32, y []float32) float32
