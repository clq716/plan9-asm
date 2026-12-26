//go:build ((amd64 && !generic) || (arm64 && !generic)) && !constantTime

package bn256

//go:noescape
func gfpAdd(c, a, b *gfP)
