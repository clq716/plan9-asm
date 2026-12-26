package guard

//go:noescape
func scoresAVX2(q, kt *float32, np int, out *float32)
