//go:build amd64 && !purego
// +build amd64,!purego

package fp25519

//go:noescape
func cswapAmd64(x, y *Elt, n uint)
