//go:build amd64 && !purego
// +build amd64,!purego

package fourq

//go:noescape
func fpHlf(c, a *Fp)
