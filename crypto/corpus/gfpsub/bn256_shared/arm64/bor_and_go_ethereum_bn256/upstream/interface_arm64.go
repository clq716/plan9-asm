//go:build (amd64 && !generic) || (arm64 && !generic)
// +build amd64,!generic arm64,!generic

package bn256

//go:noescape
func gfpSub(c, a, b *gfP)
