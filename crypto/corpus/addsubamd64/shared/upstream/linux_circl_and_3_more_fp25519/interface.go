//go:build amd64 && !purego
// +build amd64,!purego

package fp25519

//go:noescape
func addsubAmd64(x, y *Elt)
