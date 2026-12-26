//go:build amd64 && !purego
// +build amd64,!purego

package x448

//go:noescape
func diffAddAmd64(w *[5]Elt, b uint)
