package x25519

// hasBmi2Adx mirrors circl/math/fp25519's CPU feature flag. The test host
// (shanghai) has BMI2 and ADX; the flag selects the MULX/ADC path in the
// body. Tests may toggle it to exercise the legacy path too.
var hasBmi2Adx = true
