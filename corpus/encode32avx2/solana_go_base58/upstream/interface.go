//go:build amd64 && !purego

package base58

//go:noescape
func encode32AVX2(src *[32]byte, dst *[48]byte) int
