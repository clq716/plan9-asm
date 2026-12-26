//go:build amd64 && !purego

package base58

//go:noescape
func decode64AVX2(s *byte, n int, dst *[64]byte) int
