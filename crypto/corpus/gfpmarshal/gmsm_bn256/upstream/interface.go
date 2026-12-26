//go:build (amd64 || arm64 || ppc64 || ppc64le || loong64 || riscv64) && !purego

package bn256

// Marshal gfP into big endian form
//
//go:noescape
func gfpMarshal(out *[32]byte, in *gfP)
