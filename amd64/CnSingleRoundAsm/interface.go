// +build amd64

package aes

//go:noescape
func CnSingleRoundAsm(dst, src *uint64, rkeys *uint64)
