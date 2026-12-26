//go:build amd64 && !purego
// +build amd64,!purego

package x25519

//go:noescape
func doubleAmd64(x, z *Elt)
