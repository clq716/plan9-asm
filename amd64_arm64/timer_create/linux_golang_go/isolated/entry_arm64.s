//go:build arm64

// Isolated entry for timer_create (arm64).
//
// The corpus timer_create_arm64.s defines the TEXT symbol with the absolute
// prefix runtime·timer_create which duplicates a same-named symbol inside the
// real Go runtime when the test binary links. This wrapper rebinds it to a
// package-relative symbol via #define (no instruction change) and includes
// a byte-identical .h copy of the original file (D7 approach from t33:
// single-level include of .h copy avoids the go assembler's relative path
// resolution issue).
#define runtime·timer_create ·timer_create
#include "timer_create_arm64.h"
