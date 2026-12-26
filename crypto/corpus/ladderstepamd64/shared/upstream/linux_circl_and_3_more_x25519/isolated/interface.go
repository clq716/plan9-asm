//go:build amd64 && !purego
// +build amd64,!purego

package x25519

//go:noescape
func ladderStepAmd64(w *[5]Elt, b uint)
