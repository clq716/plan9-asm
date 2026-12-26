//go:build amd64 && !generic
// +build amd64,!generic

package bls12377

//go:noescape
func subAssign(a, b *fe)
