//go:build amd64 && !purego
// +build amd64,!purego

package x448

//go:noescape
func doubleAmd64(x, z *Elt)
