//go:build amd64 && !purego
// +build amd64,!purego

package x25519

import fp "github.com/cloudflare/circl/math/fp25519"

//go:noescape
func mulA24Amd64(z, x *fp.Elt)
