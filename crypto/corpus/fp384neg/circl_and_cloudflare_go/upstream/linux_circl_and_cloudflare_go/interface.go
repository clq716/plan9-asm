//go:build (!purego && arm64) || (!purego && amd64)
// +build !purego,arm64 !purego,amd64

package p384

// fp384Neg requires a reduced a, as it computes p-a.
//
//go:noescape
func fp384Neg(c, a *fp384)
