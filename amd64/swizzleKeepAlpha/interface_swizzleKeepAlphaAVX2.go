//go:build amd64

package pixelconv

//go:noescape
func swizzleKeepAlphaAVX2(dst, src []byte)
