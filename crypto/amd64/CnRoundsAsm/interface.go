// +build amd64

package aes

//go:noescape
func CnRoundsAsm(dst, src *uint64, rkeys *uint32)
