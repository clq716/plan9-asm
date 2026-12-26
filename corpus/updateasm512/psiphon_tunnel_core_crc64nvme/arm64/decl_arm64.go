package crc64nvme

// updateAsm512 extends the CRC-64/NVMe value crc over the complete 128-byte
// blocks of p and returns it. As in the amd64 original up to 127 trailing bytes
// are ignored, so callers pass a multiple of 128 bytes; for less than 128 bytes
// crc is returned unchanged. It needs the PMULL extension.
//
//go:noescape
func updateAsm512(crc uint64, p []byte) (checksum uint64)
