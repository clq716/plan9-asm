//go:build amd64 && !purego
// +build amd64,!purego

package fp25519

//go:noescape
func addAmd64(z, x, y *Elt)
