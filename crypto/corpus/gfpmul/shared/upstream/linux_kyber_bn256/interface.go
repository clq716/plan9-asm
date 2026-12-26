//go:build ((amd64 && !generic) || (arm64 && !generic)) && !constantTime

package bn256

//go:noescape
func gfpMul(c, a, b *gfP)
