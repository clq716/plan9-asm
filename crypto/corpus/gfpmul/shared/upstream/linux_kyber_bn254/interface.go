//go:build (amd64 || arm64) && !generic && !constantTime

package bn254

//go:noescape
func gfpMul(c, a, b *gfP)
