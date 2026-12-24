//go:build amd64 && !purego
// +build amd64,!purego

package x448

import fp "github.com/cloudflare/circl/math/fp448"

//go:noescape
func ladderStepAmd64(w *[5]fp.Elt, b uint)
