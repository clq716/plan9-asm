//go:build amd64 && !purego
// +build amd64,!purego

package fp25519

//go:noescape
func sqrAmd64(z, x *Elt)
