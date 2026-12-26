//go:build (amd64 || arm64 || ppc64 || ppc64le || loong64 || riscv64) && !purego

package bn256

// Set c = a - b, if c is negative, then c = c + p
//
//go:noescape
func gfpSub(c, a, b *gfP)
