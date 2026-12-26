//go:build amd64 && !purego
// +build amd64,!purego

package fourq

//go:noescape
func fpMul(c, a, b *Fp)
