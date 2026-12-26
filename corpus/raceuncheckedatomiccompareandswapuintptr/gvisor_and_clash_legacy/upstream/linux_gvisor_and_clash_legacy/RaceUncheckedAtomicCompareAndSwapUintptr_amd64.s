//go:build race && amd64
// +build race,amd64

// Shared AMD64 assembly. Build constraints belong to this package.
#include "body/RaceUncheckedAtomicCompareAndSwapUintptr_amd64.s"
