package dilithium

// packLe16NEON packs the 256 values of p, which must be below 16, into the 128
// bytes at buf: byte i is p[2i] | p[2i+1]<<4. buf must not overlap p.
// Larger values are not detected: the bytes can differ from amd64, but no more are written.
//
//go:noescape
func packLe16NEON(p *[256]uint32, buf *byte)
