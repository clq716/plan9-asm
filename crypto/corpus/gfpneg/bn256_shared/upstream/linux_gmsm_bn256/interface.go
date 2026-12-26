//go:build (amd64 || arm64 || ppc64 || ppc64le || loong64 || riscv64) && !purego

package bn256

// Set c = p - a, if c == p, then c = 0
// It seems this function's performance is worse than gfpSub with zero.
//
//go:noescape
func gfpNeg(c, a *gfP)
