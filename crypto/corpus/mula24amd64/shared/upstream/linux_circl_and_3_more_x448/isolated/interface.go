//go:build amd64 && !purego

package x448

//go:noescape
func mulA24Amd64(z, x *Elt)
