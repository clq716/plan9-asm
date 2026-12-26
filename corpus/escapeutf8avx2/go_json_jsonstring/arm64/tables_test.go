//go:build arm64 || plan9_record

package jsonstring

// From github.com/goccy/go-json, internal/jsonstring/scan_table.go (MIT License).

// The kinds of the errors of two bytes in a row ( see utf8Tables ).
const (
	utf8TooShort     = 1 << 0 // 11______ 0_______, 11______ 11______: a leading byte without its continuation
	utf8TooLong      = 1 << 1 // 0_______ 10______: a continuation byte without its leading byte
	utf8Overlong3    = 1 << 2 // 11100000 100_____
	utf8TooLarge     = 1 << 3 // 11110100 1001____, 11110100 101_____, 11110101 1001____, ...: above U+10FFFF
	utf8Surrogate    = 1 << 4 // 11101101 101_____: U+D800 to U+DFFF
	utf8Overlong2    = 1 << 5 // 1100000_ 10______
	utf8TooLarge1000 = 1 << 6 // 11110101 1000____, ...: above U+10FFFF
	utf8Overlong4    = 1 << 6 // 11110000 1000____
	utf8TwoConts     = 1 << 7 // 10______ 10______: a continuation byte, unless it is the third or the fourth
	utf8Carry        = utf8TooShort | utf8TooLong | utf8TwoConts
)

var utf8ValidationTables = utf8Tables{
	Byte1High: [16]byte{
		// 0_______: ASCII
		utf8TooLong, utf8TooLong, utf8TooLong, utf8TooLong, utf8TooLong, utf8TooLong, utf8TooLong, utf8TooLong,
		// 10______: a continuation byte
		utf8TwoConts, utf8TwoConts, utf8TwoConts, utf8TwoConts,
		// 1100____, 1101____: the leading byte of two bytes
		utf8TooShort | utf8Overlong2,
		utf8TooShort,
		// 1110____: the leading byte of three bytes
		utf8TooShort | utf8Overlong3 | utf8Surrogate,
		// 1111____: the leading byte of four bytes
		utf8TooShort | utf8TooLarge | utf8TooLarge1000 | utf8Overlong4,
	},
	Byte1Low: [16]byte{
		utf8Carry | utf8Overlong3 | utf8Overlong2 | utf8Overlong4, // ____0000
		utf8Carry | utf8Overlong2,                                 // ____0001
		utf8Carry,                                                 // ____0010
		utf8Carry,                                                 // ____0011
		utf8Carry | utf8TooLarge,                                  // ____0100
		utf8Carry | utf8TooLarge | utf8TooLarge1000,               // ____0101
		utf8Carry | utf8TooLarge | utf8TooLarge1000,
		utf8Carry | utf8TooLarge | utf8TooLarge1000,
		utf8Carry | utf8TooLarge | utf8TooLarge1000,
		utf8Carry | utf8TooLarge | utf8TooLarge1000,
		utf8Carry | utf8TooLarge | utf8TooLarge1000,
		utf8Carry | utf8TooLarge | utf8TooLarge1000,
		utf8Carry | utf8TooLarge | utf8TooLarge1000,
		utf8Carry | utf8TooLarge | utf8TooLarge1000 | utf8Surrogate, // ____1101
		utf8Carry | utf8TooLarge | utf8TooLarge1000,
		utf8Carry | utf8TooLarge | utf8TooLarge1000,
	},
	Byte2High: [16]byte{
		// ________ 0_______: ASCII
		utf8TooShort, utf8TooShort, utf8TooShort, utf8TooShort, utf8TooShort, utf8TooShort, utf8TooShort, utf8TooShort,
		// ________ 1000____
		utf8TooLong | utf8Overlong2 | utf8TwoConts | utf8Overlong3 | utf8TooLarge1000 | utf8Overlong4,
		// ________ 1001____
		utf8TooLong | utf8Overlong2 | utf8TwoConts | utf8Overlong3 | utf8TooLarge,
		// ________ 101_____
		utf8TooLong | utf8Overlong2 | utf8TwoConts | utf8Surrogate | utf8TooLarge,
		utf8TooLong | utf8Overlong2 | utf8TwoConts | utf8Surrogate | utf8TooLarge,
		// ________ 11______: a leading byte
		utf8TooShort, utf8TooShort, utf8TooShort, utf8TooShort,
	},
}
