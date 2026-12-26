//go:build amd64 && !purego
// +build amd64,!purego

package x25519

import fp "github.com/cloudflare/circl/math/fp25519"

//go:noescape
func doubleAmd64(x, z *fp.Elt)
