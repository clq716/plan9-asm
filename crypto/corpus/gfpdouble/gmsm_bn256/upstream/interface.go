//go:build (amd64 || arm64 || ppc64 || ppc64le || loong64 || riscv64) && !purego

package bn256

// Set c = a + a
//
//go:noescape
func gfpDouble(c, a *gfP)
