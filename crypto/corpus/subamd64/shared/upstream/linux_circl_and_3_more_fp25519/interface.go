//go:build amd64 && !purego
// +build amd64,!purego

package fp25519

//go:noescape
func subAmd64(z, x, y *Elt)
