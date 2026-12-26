package imagecodec

//go:noescape
func convertGray(dst *float64, src *byte, n int)
