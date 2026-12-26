//go:build (!purego && arm64) || (!purego && amd64)
// +build !purego,arm64 !purego,amd64

package p384

// fp384Add requires at least one of a and b to be reduced, and c may itself be
// non-reduced, as only a single p is conditionally subtracted.
//
//go:noescape
func fp384Add(c, a, b *fp384)
