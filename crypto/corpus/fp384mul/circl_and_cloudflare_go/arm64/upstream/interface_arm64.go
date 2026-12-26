//go:build (!purego && arm64) || (!purego && amd64)
// +build !purego,arm64 !purego,amd64

package p384

// fp384Mul accepts non-reduced operands and always returns a reduced c.
//
//go:noescape
func fp384Mul(c, a, b *fp384)
