// vim: set expandtab tabstop=2 shiftwidth=2 textwidth=80 comments=\://:

#include "textflag.h"

// Some notes before reading this file
//
// The plain Go version of this is sparseNeighbors32Go in sparse_neighbors.go,
// and the dot product in the middle of it is sparseDot32Go in sparse.go. The
// notes above each part below have the Go that part lines up with. The
// assembly doesn't go in the same order as the Go though. It checks the
// signature of every vector first, then does the dot product for just the
// ones that made it, and then packs the ones that were close enough down to
// the front of output. So where the order is different the notes have the Go
// from the original loop, and then that same Go written out the way the
// assembly does it
//
// There are 3 versions of this. They only differ in how many vectors BLOCK
// and KEEP look at at once, CANDIDATE is the exact same code in all 3:
//
//   __sparseNeighbors32_AVX:      4 at a time with 128 bit registers, for Ivy
//                                 Bridge (the E5-2667 v2) and anything else
//                                 without AVX-512
//
//   __sparseNeighbors32_AVX512VL: 8 at a time with 256 bit registers, for
//                                 Skylake and Cascade Lake Xeons
//
//   __sparseNeighbors32_AVX512:   16 at a time with 512 bit registers, for
//                                 Zen 4 and Ice Lake or newer
//
// The dot product adds up in the exact same order as sparseDot32Go, X0 gets
// the even entries and X1 gets the odd ones. So the distance is the same down
// to the last bit as the Go version, and a pair that lands right on epsilon
// doesn't change sides depending on which version ran
//
// Go assembly puts the operands in the opposite order from the Intel docs, the
// destination is always last. So VSUBSS X0, X3, X3 is X3 = X3 - X0

// const_sparse_neighbors_lanes is 0 through 15 as int32s. BLOCK adds i to
// these to get the position of each vector it is looking at. The AVX version
// only uses the first 4 and the 256 bit version only uses the first 8
DATA const_sparse_neighbors_lanes<>+0(SB)/4,  $0
DATA const_sparse_neighbors_lanes<>+4(SB)/4,  $1
DATA const_sparse_neighbors_lanes<>+8(SB)/4,  $2
DATA const_sparse_neighbors_lanes<>+12(SB)/4, $3
DATA const_sparse_neighbors_lanes<>+16(SB)/4, $4
DATA const_sparse_neighbors_lanes<>+20(SB)/4, $5
DATA const_sparse_neighbors_lanes<>+24(SB)/4, $6
DATA const_sparse_neighbors_lanes<>+28(SB)/4, $7
DATA const_sparse_neighbors_lanes<>+32(SB)/4, $8
DATA const_sparse_neighbors_lanes<>+36(SB)/4, $9
DATA const_sparse_neighbors_lanes<>+40(SB)/4, $10
DATA const_sparse_neighbors_lanes<>+44(SB)/4, $11
DATA const_sparse_neighbors_lanes<>+48(SB)/4, $12
DATA const_sparse_neighbors_lanes<>+52(SB)/4, $13
DATA const_sparse_neighbors_lanes<>+56(SB)/4, $14
DATA const_sparse_neighbors_lanes<>+60(SB)/4, $15
GLOBL const_sparse_neighbors_lanes<>(SB), RODATA|NOPTR, $64

// func __sparseNeighbors32_AVX512VL(dense []float32, signature uint64, norm2, epsilon float32, signatures []uint64, norms []float32, offsets []int32, indices []int32, values []float32, output []int32) int
//
// Same as __sparseNeighbors32_AVX but BLOCK and KEEP do 8 at a time with
// AVX-512, for Skylake and Cascade Lake Xeons. CANDIDATE is the exact same
// code
//
// What is different from the AVX version:
//
//   - BLOCK uses VPTESTMQ for the if and VPCOMPRESSD to do the packing, so
//     there is no pack table. See the notes above BLOCK
//   - KEEP does the same thing with VPTESTNMD and VPCOMPRESSD
//   - BLOCK and KEEP leave the top halves of the YMM registers dirty, so there
//     is a VZEROUPPER after each of them
//
// This uses 256 bit registers (AVX-512VL) instead of 512 bit ones. On Skylake
// and Cascade Lake anything 512 bit drops the clock speed of the core for a
// while after, and CANDIDATE right after this would be stuck running slower
// too. 256 bit AVX-512 instructions like these don't do that. Anything newer
// gets __sparseNeighbors32_AVX512
// https://travisdowns.github.io/blog/2020/01/17/avxfreq1.html
TEXT ·__sparseNeighbors32_AVX512VL(SB), NOSPLIT, $0-192
  MOVQ signature+24(FP),       R8 // Load our signature into R8
  MOVQ signatures_base+40(FP), SI // Load the pointer of signatures into SI
  MOVQ signatures_len+48(FP),  CX // Load the number of vectors into CX
  MOVQ output_base+160(FP),    DI // Load the pointer of output into DI

  XORQ AX, AX // AX = i, the vector we are looking at
  XORQ DX, DX // DX = how many candidates we have written into output so far

  VPBROADCASTQ signature+24(FP),                Y0 // Y0 = our signature in all 4 lanes
  VMOVDQU      const_sparse_neighbors_lanes<>(SB), Y1 // Y1 = [0, 1, ..., 7], the position of each vector in the first block
  MOVL         $8,                              R9 // R9 = 8
  VPBROADCASTD R9,                              Y2 // Y2 = 8 in all 8 lanes, we add this to Y1 for each block

  CMPQ CX, $8 // Do we have at least 8 vectors?
  JB   TAIL   // If we don't then jump straight to TAIL

  // BLOCK does the same thing as BLOCK in the AVX version, which is this part
  // of the loop in sparseNeighbors32Go:
  //
  //   for i := range signatures {
  //     if signature&signatures[i] == 0 {
  //       continue
  //     }
  //     ...
  //   }
  //
  // But 8 vectors at a time. Written out in Go each loop is:
  //
  //   for n := range 8 {
  //     if signature&signatures[i+n] != 0 {
  //       output[candidates] = int32(i + n)
  //       candidates++
  //     }
  //   }
  //   i += 8
  //
  // There are no branches in it though:
  //
  //   VPTESTMQ ANDs 4 signatures with ours and sets a bit in a mask register
  //   for each one that isn't zero. Doing it twice and shifting one of them
  //   up gets us 8 bits for 8 vectors in K1, that is the if
  //
  //   VPCOMPRESSD takes the lanes of Y1 that have their bit set in K1 and
  //   packs them down to the bottom of Y3. Y1 is [i, i+1, ..., i+7], so if
  //   only i+2 and i+5 are candidates we get [i+2, i+5, 0, 0, 0, 0, 0, 0]. We
  //   store all 8 lanes and then only move forward by how many bits were set,
  //   so the zeros just get written over by the next block. In a block we
  //   have looked at 8 more vectors than we could have written, so this can
  //   never write past the end of output
  //
  // VPCOMPRESSD can write straight to memory, but on Zen 4 that was 13 times
  // slower than compressing into Y3 and storing that. For 4096 signatures it
  // took 5451ns instead of 405ns on a 7950X. So it always goes through a
  // register
  BLOCK:
    VPTESTMQ      (SI)(AX*8),   Y0, K1 // K1 bit n = 1 if signatures[i+n] & our signature isn't zero, for the first 4
    VPTESTMQ      32(SI)(AX*8), Y0, K2 // K2 is the same thing for the next 4
    KSHIFTLW      $4,  K2, K2          // Shift K2 up by 4 so it lines up with vectors 4 to 7
    KORW          K2,  K1, K1          // K1 = K1 | K2, now K1 has 1 bit for each of the 8 vectors
    VPCOMPRESSD.Z Y1,  K1, Y3          // Pack the positions of the candidates down to the bottom of Y3
    VMOVDQU32     Y3,  (DI)(DX*4)      // Store all 8 lanes at output[DX], only the candidates at the bottom stick
    KMOVW         K1,  R10             // R10 = K1 so we can count the bits
    POPCNTL       R10, R10             // R10 = how many candidates were in this block
    ADDQ          R10, DX              // Move DX forward by that many
    VPADDD        Y2,  Y1, Y1          // Add 8 to every lane of Y1 for the next block
    ADDQ          $8,  AX              // i += 8
    LEAQ          8(AX), R10           // R10 = i + 8, where the next block would end
    CMPQ          R10, CX              // Is there a whole block left?
    JBE           BLOCK                // If there is then jump back to BLOCK

  // There are less than 8 vectors left, TAIL does them 1 at a time the same
  // way TAIL does in the AVX version. Written out in Go it is:
  //
  //   for ; i < len(signatures); i++ {
  //     output[candidates] = int32(i)
  //     if signature&signatures[i] != 0 {
  //       candidates++
  //     }
  //   }
  TAIL:
    CMPQ  AX, CX         // Have we checked every vector?
    JAE   FILTERED       // If we have then jump to FILTERED
    MOVQ  (SI)(AX*8), R9 // R9 = signatures[i]
    MOVL  AX, (DI)(DX*4) // output[DX] = i, this only sticks if i is a candidate
    XORL  R10, R10       // Zero R10 so that SETNE below only has to set the low byte
    ANDQ  R8,  R9        // R9 = R9 & our signature, this sets ZF if they have no bits in common
    SETNE R10B           // R10 = 1 if they have a bit in common, 0 if they don't
    ADDQ  R10, DX        // Move DX forward by 1 only if i was a candidate
    INCQ  AX             // i++
    JMP   TAIL           // Jump back to TAIL

  // We're done with the 256 bit registers for now, clear the top halves so the
  // scalar instructions below don't have to deal with them
  FILTERED:
  VZEROUPPER

  // Everything from here to KEEP is the same as the AVX version, see the notes
  // there. CANDIDATE is the rest of the loop in sparseNeighbors32Go, but only
  // for the candidates:
  //
  //   start, end := offsets[i], offsets[i+1]
  //   dot := sparseDot32Go(dense, indices[start:end], values[start:end])
  //   distance := norm2 + norms[i] - 2*dot
  //   if distance <= epsilon {
  //     output[count] = int32(i)
  //     count++
  //   }
  //
  // Written out in Go the way it is done here, with DI walking over the
  // candidates and R9 as where the candidates end:
  //
  //   for j, c := range output[:candidates] {
  //     start, end := offsets[c], offsets[c+1]
  //     dot := sparseDot32Go(dense, indices[start:end], values[start:end])
  //     distance := norm2 + norms[c] - 2*dot
  //     if !(distance <= epsilon) {
  //       output[j] = -1
  //     }
  //   }
  LEAQ (DI)(DX*4), R9 // R9 = &output[DX], where the candidates end
  MOVQ DI,         R8 // R8 = &output[0], KEEP writes the neighbors starting from here

  MOVQ   dense_base+0(FP),     AX  // Load the pointer of dense into AX
  MOVQ   indices_base+112(FP), BX  // Load the pointer of indices into BX
  MOVQ   values_base+136(FP),  CX  // Load the pointer of values into CX
  MOVQ   offsets_base+88(FP),  DX  // Load the pointer of offsets into DX
  MOVQ   norms_base+64(FP),    SI  // Load the pointer of norms into SI
  VMOVSS norm2+32(FP),         X14 // X14 = our squared norm
  VMOVSS epsilon+36(FP),       X15 // X15 = epsilon

  CMPQ DI, R9 // Do we have any candidates?
  JAE  DONE   // If we don't then jump straight to DONE

  // Same as CANDIDATE in the AVX version. c is i in sparseNeighbors32Go:
  //
  //   start, end := offsets[i], offsets[i+1]
  //
  // And X0 and X1 are the 2 sums from sparseDot32Go:
  //
  //   var a, b float32
  CANDIDATE:
    MOVLQSX (DI),          R10      // R10 = c, the candidate we are looking at
    VADDSS  (SI)(R10*4),   X14, X3  // X3 = our norm + norms[c], the first part of the distance
    MOVLQSX (DX)(R10*4),   R11      // R11 = offsets[c], where c's entries start
    MOVLQSX 4(DX)(R10*4),  R12      // R12 = offsets[c+1], where c's entries end
    SUBQ    R11,           R12      // R12 = how many entries c has

    VXORPS X0, X0, X0 // Zero out X0, the sum for the first entry of each pair
    VXORPS X1, X1, X1 // Zero out X1, the sum for the second entry of each pair

    CMPQ R12, $2 // Do we have at least 2 entries?
    JB   SINGLE  // If we don't then jump straight to SINGLE

    // Same as PAIR in the AVX version. In sparseDot32Go it is:
    //
    //   for ; i+2 <= count; i += 2 {
    //     a += dense[indices[i]] * values[i]
    //     b += dense[indices[i+1]] * values[i+1]
    //   }
    PAIR:
      MOVQ    (BX)(R11*4), R13          // Load the next 2 indicies into R13 at once, the first one is the low 32 bits and the second is the high 32 bits
      MOVLQSX R13,         R10          // R10 = the low 32 bits of R13 sign extended, this is the first index
      SARQ    $32,         R13          // Shift R13 right by 32 keeping the sign, now R13 is the second index
      VMOVSS  (AX)(R10*4), X2           // X2 = dense[R10]
      VMOVSS  (AX)(R13*4), X4           // X4 = dense[R13]
      VMULSS  (CX)(R11*4), X2,  X2      // X2 = values[R11] * X2
      VMULSS  4(CX)(R11*4), X4, X4      // X4 = values[R11+1] * X4
      VADDSS  X2,          X0,  X0      // X0 = X0 + X2
      VADDSS  X4,          X1,  X1      // X1 = X1 + X4
      ADDQ    $2,          R11          // Move R11 forward by 2 entries
      SUBQ    $2,          R12          // Subtract 2 from R12 since we just did 2 entries
      CMPQ    R12,         $2           // Are there still at least 2 left?
      JAE     PAIR                      // If there are then jump back to PAIR, otherwise fall through to SINGLE

    // If the count was odd there is 1 entry left over. In sparseDot32Go that
    // is:
    //
    //   if i < count {
    //     a += dense[indices[i]] * values[i]
    //   }
    SINGLE:
      TESTQ   R12,         R12     // Is R12 zero?
      JZ      DISTANCE             // If it is then there is nothing left, jump straight to DISTANCE
      MOVLQSX (BX)(R11*4), R10     // Load the last index into R10
      VMOVSS  (AX)(R10*4), X2      // X2 = dense[R10]
      VMULSS  (CX)(R11*4), X2, X2  // X2 = values[R11] * X2
      VADDSS  X2,          X0, X0  // X0 = X0 + X2

    // Same as DISTANCE in the AVX version, see the notes there. In
    // sparseNeighbors32Go this is:
    //
    //   dot := sparseDot32Go(...) // which ends with return a + b
    //   distance := norm2 + norms[i] - 2*dot
    //   if distance <= epsilon {
    //     output[count] = int32(i)
    //     count++
    //   }
    DISTANCE:
      VADDSS   X1,  X0, X0      // X0 = X0 + X1, this is our dot product
      VADDSS   X0,  X0, X0      // X0 = X0 + X0, which is exactly 2 * dot without needing a constant
      VSUBSS   X0,  X3, X3      // X3 = X3 - X0, this is the distance
      VUCOMISS X3,  X15         // Compare epsilon to the distance, CF is set if epsilon < distance or either is NaN
      SBBL     R13, R13         // R13 = R13 - R13 - CF, so -1 if c is too far away and 0 if it is close enough
      ORL      R13, (DI)        // output[j] = output[j] | R13, c stays c if it is close enough and becomes -1 if it isn't
      ADDQ     $4,  DI          // Move DI forward to the next candidate
      CMPQ     DI,  R9          // Have we done every candidate?
      JB       CANDIDATE        // If we haven't then jump back to CANDIDATE

  // KEEP is the same as KEEP in the AVX version, see the notes there. Written
  // out in Go it is:
  //
  //   count := 0
  //   for _, c := range output[:candidates] {
  //     if c >= 0 {
  //       output[count] = c
  //       count++
  //     }
  //   }
  //
  // But 8 at a time, and with VPCOMPRESSD instead of the pack table. VPTESTNMD
  // against just the top bit sets a bit in K1 for every lane that isn't -1,
  // and those are the ones VPCOMPRESSD keeps
  MOVQ         output_base+160(FP), DI  // DI = &output[0] again, KEEP reads from the start
  MOVL         $0x80000000,         R10 // R10 = just the top bit of an int32
  VPBROADCASTD R10,                 Y5  // Y5 = just the top bit in all 8 lanes
  LEAQ         32(DI),              R10 // R10 = where the first 8 would end
  CMPQ         R10,                 R9  // Are there at least 8 candidates?
  JA           KEEPTAIL                 // If there aren't then jump straight to KEEPTAIL

  KEEP:
    VMOVDQU32     (DI), Y4             // Y4 = the next 8 candidates, each one is either c or -1
    VPTESTNMD     Y5,   Y4, K1         // K1 bit n = 1 if lane n doesn't have the top bit set, so it is c and not -1
    VPCOMPRESSD.Z Y4,   K1, Y6         // Pack the ones we are keeping down to the bottom of Y6
    VMOVDQU32     Y6,   (R8)           // Store all 8 lanes where the next neighbor goes, only the neighbors at the bottom stick
    KMOVW         K1,   R10            // R10 = K1 so we can count the bits
    POPCNTL       R10,  R10            // R10 = how many we kept
    LEAQ          (R8)(R10*4), R8      // Move R8 forward by that many
    ADDQ          $32,  DI             // Move DI forward to the next 8
    LEAQ          32(DI), R10          // R10 = where the next 8 would end
    CMPQ          R10,  R9             // Are there at least 8 left?
    JBE           KEEP                 // If there are then jump back to KEEP

  // There are less than 8 candidates left, KEEPTAIL does them 1 at a time the
  // same way KEEPTAIL does in the AVX version
  KEEPTAIL:
    CMPQ DI,  R9          // Have we looked at every candidate?
    JAE  KEPT             // If we have then jump to KEPT
    MOVL (DI), R10        // R10 = the next candidate, either c or -1
    MOVL R10, (R8)        // Write it where the next neighbor goes, this only sticks if it isn't -1
    NOTL R10              // Flip every bit of R10, now the top bit is 1 if it was c and 0 if it was -1
    SHRL $31, R10         // Shift the top bit down, R10 = 1 if we are keeping it and 0 if we aren't
    LEAQ (R8)(R10*4), R8  // Move R8 forward by 1 int32 only if we kept it
    ADDQ $4,  DI          // Move DI forward to the next candidate
    JMP  KEEPTAIL         // Jump back to KEEPTAIL

  // KEEP used the 256 bit registers again, so clear the top halves before we
  // go back to Go
  KEPT:
  VZEROUPPER

  // DONE is the return count at the end of sparseNeighbors32Go
  DONE:
    MOVQ output_base+160(FP), DI  // Load the pointer of output into DI again
    SUBQ DI,                  R8  // R8 = how many bytes of neighbors we wrote
    SHRQ $2,                  R8  // Divide by 4 to get how many neighbors that is
    MOVQ R8,                  ret+184(FP) // Return how many neighbors we found
    RET
