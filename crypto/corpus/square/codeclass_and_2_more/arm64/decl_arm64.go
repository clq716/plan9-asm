package curve25519

// square sets out = in * in modulo 2^255-19 in five 51-bit limbs, with exactly the
// limbs of the amd64 original (SUPERCOP amd64-51): the 128-bit column sums are
// carried once from all limbs at once, then once from limb 0 to limb 4, and the
// last carry is added to limb 0 times 19. Limbs of in may reach about 2^54
// (sums of reduced elements and 2p); the result limbs are below 2^51 except
// limb 0, which stays below 2^51 + 2^9 for input limbs below 2^51 and below
// 2^51 + 2^15 for input limbs up to 2^54. out may alias in.
//
//go:noescape
func square(out, in *[5]uint64)
