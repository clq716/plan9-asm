package highwayhash

//go:noescape
func updateArm64(state *[16]uint64, msg []byte)

func runUpdate(state *[16]uint64, msg []byte) {
	updateArm64(state, msg)
}
