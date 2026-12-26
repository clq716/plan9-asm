package guard

//go:noescape
func dot4avx2(a, b *int8, k int, out *[4]int32)
