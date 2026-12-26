// Origin: digest from dchest/siphash, siphash.go (CC0-1.0).

package siphash

// digest is the streaming state of github.com/dchest/siphash. The assembly uses
// v0-v3 only.
type digest struct {
	v0, v1, v2, v3 uint64
	k0, k1         uint64
	x              [8]byte
	nx             int
	size           int
	t              uint8
}

// blocks compresses the len(p)/8 complete little-endian 8-byte words of p into
// v0-v3 of d with two SipRounds each (SipHash-2-4).
//
// Every length is valid. The up to 7 bytes behind the last word are ignored and
// not read. No alignment is required. d must not overlap p.
//
//go:noescape
func blocks(d *digest, p []uint8)
