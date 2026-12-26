//go:build amd64

// Isolated entry for sched_getaffinity (amd64).
//
// The corpus sched_getaffinity_amd64.s defines the TEXT symbol with the absolute
// prefix runtime·sched_getaffinity which duplicates a same-named symbol inside the
// real Go runtime when the test binary links. This wrapper rebinds it to a
// package-relative symbol via #define (no instruction change) and includes
// a byte-identical .h copy of the original file (D7 approach from t33:
// single-level include of .h copy avoids the go assembler's relative path
// resolution issue).
#define runtime·sched_getaffinity ·sched_getaffinity
#include "sched_getaffinity_amd64.h"
