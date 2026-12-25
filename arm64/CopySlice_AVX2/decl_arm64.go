package asmpkg

// CopySlice copies min(len(dst), len(src)) bytes from src to dst. The parameter len is
// ignored, as in the original, which takes the length from src. Unlike the original it
// never touches memory outside the slices, whatever their lengths are. dst may overlap
// src only if it starts at or before src.
//
//go:noescape
func CopySlice(dst, src []byte, len int)
