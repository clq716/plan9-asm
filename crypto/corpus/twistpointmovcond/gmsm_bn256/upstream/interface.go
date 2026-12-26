//go:build (amd64 || arm64 || ppc64 || ppc64le || loong64) && !purego

package bn256

// If cond is 0, sets res = b, otherwise sets res = a.
//
//go:noescape
func twistPointMovCond(res, a, b *twistPoint, cond int)
