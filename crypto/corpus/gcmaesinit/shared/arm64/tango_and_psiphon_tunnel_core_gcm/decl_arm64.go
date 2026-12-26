package gcm

//go:noescape
func gcmAesInit(productTable *[256]byte, ks []uint32)
