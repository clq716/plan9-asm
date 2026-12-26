package sm3

// blockMultBy8 runs the SM3 compression function on eight independent streams.
// Stream i has its state in dig[i] and its message in p[i], blocks*64 bytes
// long. dig and p point to tables of eight pointers, which are only read; the
// states and messages can be anywhere, but no state may overlap another one or
// a message.
//
// buffer is scratch space of at least 2432 bytes, as for the amd64 version
// (upstream passes 3456), and must not overlap anything else. With blocks <= 0
// nothing happens. The CPU must have the SM3 instructions; the function does not
// check this. No pointer needs an alignment beyond that of its type.
//
//go:noescape
func blockMultBy8(dig **[8]uint32, p **byte, buffer *byte, blocks int)
