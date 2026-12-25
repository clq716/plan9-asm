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

// once compresses the 8-byte block d.x into v0-v3 of d with two SipRounds
// (SipHash-2-4). The other fields are not modified.
//
//go:noescape
func once(d *digest)
