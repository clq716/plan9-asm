package jsonstring

import "unsafe"

// nibbleTables selects the bytes b with Lo[b&15] & Hi[b>>4] != 0.
type nibbleTables struct {
	Lo [16]byte
	Hi [16]byte
}

// utf8Tables holds the errors of two bytes in a row by the high and the low
// nibble of the first and the high nibble of the second byte (Keiser, Lemire).
type utf8Tables struct {
	Byte1High [16]byte
	Byte1Low  [16]byte
	Byte2High [16]byte
}

// escapeUTF8NEON copies the n bytes at src to dst and replaces the bytes selected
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
// tables selects ASCII only, and seqs is 0 for every byte of 0x80 or more. Text
// that is not ASCII is validated in blocks of 32 bytes. In a block with invalid
// UTF-8 or with U+2028 or U+2029 it stops at the character that the block before
// left open, or else at the first byte of the block that is not ASCII. It never
// stops within a valid character.
//
//go:noescape
func escapeUTF8NEON(dst, src unsafe.Pointer, n int, tables *nibbleTables, seqs *[256]uint64, utf8 *utf8Tables) (consumed, written int)
