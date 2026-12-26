//go:build amd64

package pixelconv

//go:noescape
func swizzleKeepAlphaSSSE3(dst, src []byte)
