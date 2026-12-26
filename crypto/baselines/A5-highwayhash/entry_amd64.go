package highwayhash

//go:noescape
func updateSSE4(state *[16]uint64, msg []byte)

func runUpdate(state *[16]uint64, msg []byte) {
	updateSSE4(state, msg)
}
