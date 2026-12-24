package simdjson

// Minimal same-version support definitions needed by the verbatim upstream
// find_subroutines_amd64.go wrapper file (from minio/simdjson-go
// 20f0d8f7fb4b83073553b8e6ae82e3cb9700c92b parsed_json.go).
const indexSize = 1536
const indexSizeWithSafetyBuffer = indexSize - 128

type indexChan struct {
	indexes *[indexSize]uint32
	length  int
	index   int
}
