//go:build (amd64 || arm64 || ppc64 || ppc64le || loong64) && !purego

package sm4

//go:noescape
func encryptSm4Ecb(xk *uint32, dst, src []byte)
