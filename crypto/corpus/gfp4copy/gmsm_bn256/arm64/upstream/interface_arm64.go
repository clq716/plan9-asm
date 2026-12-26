//go:build (amd64 || arm64 || ppc64 || ppc64le || loong64) && !purego

package bn256

//go:noescape
func gfp4Copy(res, in *gfP4)
