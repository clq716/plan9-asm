package atomicbitops

// Exported for the comparison with the replacement.
var (
	OfficialAndUint32 = andUint32
)

// SetLSE selects the LSE path, as gVisor does on CPUs that have these instructions.
func SetLSE(on bool) { arm64HasATOMICS = on }
