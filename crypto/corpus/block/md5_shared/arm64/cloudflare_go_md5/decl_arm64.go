package md5

const BlockSize = 64

type digest struct {
	s   [4]uint32
	x   [BlockSize]byte
	nx  int
	len uint64
}

//go:noescape
func block(dig *digest, p []byte)
