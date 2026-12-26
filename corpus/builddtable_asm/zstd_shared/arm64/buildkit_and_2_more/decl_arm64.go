package zstd

const (
	maxTableLog                     = 9
	maxTablesize                    = 1 << maxTableLog
	maxTableMask                    = maxTablesize - 1
	maxSymbolValue                  = 255
	maxMatchLengthSymbol            = 52
	errorCorruptedNormalizedCounter = 1
	errorNewStateTooBig             = 2
	errorNewStateNoBits             = 3
)

type decSymbol uint64

type fseDecoder struct {
	dt             [maxTablesize]decSymbol
	symbolLen      uint16
	actualTableLog uint8
	maxBits        uint8

	stateTable [256]uint16
	norm       [maxSymbolValue + 1]int16
	preDefined bool
}

type buildDtableAsmContext struct {
	stateTable *uint16
	norm       *int16
	dt         *uint64

	errParam1 uint64
	errParam2 uint64
}

//go:noescape
func buildDtable_asm(s *fseDecoder, ctx *buildDtableAsmContext) int
