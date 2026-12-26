//go:build (amd64 || arm64 || ppc64 || ppc64le || loong64) && !purego

package sm4

//go:noescape
func decryptBlocksChain(xk *uint32, dst, src []byte, iv *byte)
