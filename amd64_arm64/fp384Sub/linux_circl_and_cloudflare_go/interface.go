//go:build (!purego && arm64) || (!purego && amd64)
// +build !purego,arm64 !purego,amd64

package p384

// fp384Sub requires a reduced b.
//
//go:noescape
func fp384Sub(c, a, b *fp384)
