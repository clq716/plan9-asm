//go:build amd64 || arm64

package imagecodec

// rgbFromRGBA 把 n 个 RGBA 像素去掉 alpha 写入 dst，n 为 8 的倍数，dst 在 3n 字节之后保留 8 字节
//
//go:noescape
func rgbFromRGBA(dst, src *byte, n int)
