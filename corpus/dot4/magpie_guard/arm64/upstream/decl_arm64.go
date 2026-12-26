// Origin: yetone/magpie, internal/pii/guard/kernel_arm64.go (MIT).

// From github.com/yetone/magpie, MIT licence.

// Package upstream holds the arm64 version of magpie as the baseline for the
// benchmark of the port in the parent directory.
package upstream

//go:noescape
func Dot4(a, b *int8, k int, out *[4]int32)
