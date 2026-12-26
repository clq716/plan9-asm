//go:build amd64 && !purego
// +build amd64,!purego

package fp25519

//go:noescape
func modpAmd64(z *Elt)
