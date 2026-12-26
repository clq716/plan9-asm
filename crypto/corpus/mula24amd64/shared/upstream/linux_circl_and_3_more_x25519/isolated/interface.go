//go:build amd64 && !purego

package x25519

//go:noescape
func mulA24Amd64(z, x *Elt)
