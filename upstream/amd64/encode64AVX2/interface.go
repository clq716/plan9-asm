//go:build amd64 && !purego

package base58

//go:noescape
func encode64AVX2(src *[64]byte, dst *[96]byte) int
