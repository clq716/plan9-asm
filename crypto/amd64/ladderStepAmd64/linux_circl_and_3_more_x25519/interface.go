//go:build amd64 && !purego
// +build amd64,!purego

package x25519

import fp "github.com/cloudflare/circl/math/fp25519"

//go:noescape
func ladderStepAmd64(w *[5]fp.Elt, b uint)
