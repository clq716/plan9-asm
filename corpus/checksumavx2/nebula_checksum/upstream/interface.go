package checksum

//go:noescape
func checksumAVX2(buf []byte, initial uint16) uint16
