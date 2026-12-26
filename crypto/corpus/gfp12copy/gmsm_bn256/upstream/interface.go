//go:build (amd64 || arm64 || ppc64 || ppc64le || loong64) && !purego

package bn256

//go:noescape
func gfp12Copy(res, in *gfP12)
