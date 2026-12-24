//go:build linux && arm64

// Isolated entry: include a byte-identical local copy of the original
// secretEraseRegisters_arm64.s body.
#include "_body_arm64.s"
