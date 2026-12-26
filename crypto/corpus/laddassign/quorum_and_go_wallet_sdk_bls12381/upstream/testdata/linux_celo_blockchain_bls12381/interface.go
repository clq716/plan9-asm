//go:build amd64 && !generic
// +build amd64,!generic

package bls12381

//go:noescape
func laddAssign(a, b *fe)
