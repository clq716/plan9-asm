package bigmod

import "unsafe"

func unsafeSlice(u []uint) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(&u[0])), len(u)*int(unsafe.Sizeof(u[0])))
}
