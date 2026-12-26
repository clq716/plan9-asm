//go:build amd64
// +build amd64

package hash_avx2

//go:noescape
func HashP(left, right *[64]uint32, flags uint32, key *[8]uint32, out *[64]uint32, n int)
