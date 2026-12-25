package rle

// decodeBytesBitpackSVE unpacks count&^7 values of bitWidth bits, first value in the
// lowest bits, to one byte each. bitWidth is 0..8; 0 writes zeros. It reads exactly
// count/8*bitWidth bytes of src and writes count&^7 bytes of dst. The two may overlap
// if the bytes written end at or before the end of the bytes read. Any other overlap
// may give wrong results. It needs a CPU with SVE.
//
//go:noescape
func decodeBytesBitpackSVE(dst, src []byte, count, bitWidth uint)
