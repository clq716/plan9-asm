package guard

//go:noescape
func geluAVX2(row, bias, smooth *float32, n int, k *[23][8]uint32)
