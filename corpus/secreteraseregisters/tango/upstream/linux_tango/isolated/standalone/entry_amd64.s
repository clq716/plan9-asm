//go:build linux && amd64

// Isolated entry: include a byte-identical local copy of the original
// secretEraseRegisters_amd64.s body. The symbol already uses package-local
// notation, so no namespace rebinding is needed.
#include "_body_amd64.s"
