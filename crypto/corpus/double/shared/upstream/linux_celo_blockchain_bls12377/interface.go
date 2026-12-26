//go:build amd64 && !generic
// +build amd64,!generic

package bls12377

//go:noescape
func double(c, a *fe)
