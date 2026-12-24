//go:build amd64 && !purego

package base58

//go:noescape
func decode32AVX2(s *byte, n int, dst *[32]byte) int
