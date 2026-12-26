//go:build (amd64 || arm64) && !purego

package sm4

//go:noescape
func gcmSm4Finish(productTable *[256]byte, tagMask, T *[16]byte, pLen, dLen uint64)
