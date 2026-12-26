package rtsecret

// secretEraseRegisters erases the registers used inside secret.Do.
func secretEraseRegisters()

// probeErase is the test trampoline: it writes sentinels into caller-saved
// registers, calls secretEraseRegisters, and records the resulting registers
// into the 51/97-word out buffer (layout documented in probe_{amd64,arm64}.s).
func probeErase(out *uint64)
