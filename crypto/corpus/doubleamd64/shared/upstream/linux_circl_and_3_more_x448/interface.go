//go:build amd64 && !purego
// +build amd64,!purego

package x448

import fp "github.com/cloudflare/circl/math/fp448"

//go:noescape
func doubleAmd64(x, z *fp.Elt)
