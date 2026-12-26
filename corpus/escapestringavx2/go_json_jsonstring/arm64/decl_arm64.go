package jsonstring

import "unsafe"

// nibbleTables selects the bytes b with Lo[b&15] & Hi[b>>4] != 0.
type nibbleTables struct {
	Lo [16]byte
	Hi [16]byte
}

// escapeStringNEON copies the n bytes at src to dst and replaces the bytes selected
// by tables with the text of seqs: up to six bytes in the low bytes of the word,
// their number in the top byte. It returns the numbers of bytes read and written.
// It stops
//   - at a selected byte whose sequence is 0,
//   - after a replacement that leaves fewer than 32 bytes of src,
//   - when fewer than 32 bytes are left at a multiple of 32.
//
// The results are those of the amd64 original. dst must have room for 6*n+32
// bytes and must not overlap src; bytes after the written ones are undefined.
//
//go:noescape
func escapeStringNEON(dst, src unsafe.Pointer, n int, tables *nibbleTables, seqs *[256]uint64) (consumed, written int)
