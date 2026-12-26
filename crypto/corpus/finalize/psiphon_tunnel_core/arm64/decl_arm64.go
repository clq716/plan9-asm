// Origin: digest from dchest/siphash, siphash.go (CC0-1.0).

package siphash

// digest is the streaming state of github.com/dchest/siphash. The assembly uses
// v0-v3 and x.
type digest struct {
	v0, v1, v2, v3 uint64
	k0, k1         uint64
	x              [8]byte
	nx             int
	size           int
	t              uint8
}

// finalize compresses the last block d.x, which already holds the padding and
// the length byte, and returns the 64-bit SipHash-2-4 value. It does not modify
// d: Sum64 of the package calls it on the live digest.
//
//go:noescape
func finalize(d *digest) uint64
