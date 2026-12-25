package hashtable

import "unsafe"

func crc32Int64BatchHash(data unsafe.Pointer, hashes *uint64, length int)
