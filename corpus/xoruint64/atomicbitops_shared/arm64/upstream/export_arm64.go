package atomicbitops

// Exported for the comparison with the replacement.
var (
	OfficialXorUint64 = xorUint64
)

// SetLSE selects the LSE path, as gVisor does on CPUs that have these instructions.
func SetLSE(on bool) { arm64HasATOMICS = on }
