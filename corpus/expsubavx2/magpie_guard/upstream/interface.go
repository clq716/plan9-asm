package guard

//go:noescape
func expSubAVX2(p *float32, n int, mx float32, k *[23][8]uint32)
