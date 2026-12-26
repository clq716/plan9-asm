package zenq

import "unsafe"

// GetG returns the pointer to the current goroutine
// defined in the asm files
func GetG() unsafe.Pointer
