//go:build amd64 || arm64

package imagecodec

// convertGray 把 n 个灰度像素乘 0x101 转为 float64 写入 dst 每个像素的四个分量
//
//go:noescape
func convertGray(dst *float64, src *byte, n int)
