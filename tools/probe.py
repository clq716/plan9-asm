#!/usr/bin/env python3
"""Instruction timing on one core of an arm64 machine: python3 probe.py <core>

Writes C with inline assembly for 325 items, compiles it with gcc, runs it and prints
group|kind|item|cycles; the results for Kunpeng 920B are in hardware.csv, together with
some items measured later. Cycles come from a chain of dependent ADDs that is timed next
to every item, so a changing clock does not matter."""
import json
import subprocess
import sys

I = []   # (group, kind, name, ops per body, body)
def T(g, name, one, n=24, regs=None):
    """reciprocal throughput: n independent copies; {i} runs over registers"""
    I.append((g, 'tp', name, n, "\n".join(one.format(i=8 + k % 20, j=8 + (k + 7) % 20, k=k, o=(k % 16) * 32, x=9 + k % 14, y=9 + (k + 5) % 14, p=1 + k % 7) for k in range(n))))
def L(g, name, chain, n=12, div=1):
    """latency: n dependent copies"""
    I.append((g, 'lat', name, n * div, "\n".join([chain] * n)))
def R(g, name, body, ops=1):
    """whole body, cycles per body / ops"""
    I.append((g, 'body', name, ops, body))
V = "v{i}.16b, v{i}.16b, v0.16b"
# ---- scalar
g = 'scalar'
L(g, 'add x', 'add x9,x9,x10'); T(g, 'add x', 'add x{x},x24,x25'); T(g, 'add x,lsl #3', 'add x{x},x24,x25,lsl #3'); T(g, 'eor x,ror', 'eor x{x},x24,x25,ror #7'); L(g, 'eor x,ror', 'eor x9,x10,x9,ror #7')
T(g, 'ror imm', 'ror x{x},x24,#7'); T(g, 'extr', 'extr x{x},x24,x25,#7'); T(g, 'mul', 'mul x{x},x24,x25'); L(g, 'mul', 'mul x9,x9,x10'); T(g, 'umulh', 'umulh x{x},x24,x25'); L(g, 'umulh', 'umulh x9,x9,x10')
T(g, 'madd', 'madd x{x},x24,x25,x23'); L(g, 'madd (accumulator)', 'madd x9,x10,x11,x9'); L(g, 'madd (factor)', 'madd x9,x9,x11,x10'); T(g, 'umaddl', 'umaddl x{x},w24,w25,x23')
R(g, 'mul+umulh pair, same operands (12 pairs)', "\n".join(f"mul x{9+k%14},x24,x25\numulh x{9+(k+7)%14},x24,x25" for k in range(12)), 12)
R(g, 'adds + 19 adcs, one flag chain, independent data', "adds x9,x24,x25\n" + "\n".join(f"adcs x{9+k%14},x24,x25" for k in range(1, 20)), 20)
R(g, 'sbcs x20, one flag chain', "subs x9,x24,x25\n" + "\n".join(f"sbcs x{9+k%14},x24,x25" for k in range(1, 20)), 20)
L(g, 'adcs, data and flag dependent', 'adcs x9,x9,x24', 20)
R(g, 'two adcs chains of 8 one after the other', ("adds x9,x24,x25\n" + "\n".join(f"adcs x{9+k},x24,x25" for k in range(1, 8)) + "\nadds x9,x9,x25\n" + "\n".join(f"adcs x{9+k},x{9+k},x25" for k in range(1, 8))), 16)
R(g, 'adcs with ldp between', "adds x9,x24,x25\n" + "\n".join(f"ldp x{11+(k%5)*2},x{12+(k%5)*2},[x0,#{(k%8)*16}]\nadcs x{11+(k%5)*2},x{11+(k%5)*2},x25\nadcs x{12+(k%5)*2},x{12+(k%5)*2},x25" for k in range(10)), 20)
T(g, 'cset (after one cmp)', 'cset x{x},cs'); T(g, 'csel', 'csel x{x},x24,x25,cs'); T(g, 'adc x,xzr', 'adc x{x},x24,xzr'); T(g, 'cmp', 'cmp x24,x{x}'); T(g, 'ands', 'ands x{x},x24,x25')
T(g, 'udiv 64', 'udiv x{x},x24,x25', 12); L(g, 'udiv 64', 'udiv x9,x24,x9\norr x9,x9,x25', 6); T(g, 'rbit', 'rbit x{x},x24'); T(g, 'clz', 'clz x{x},x24'); T(g, 'rev', 'rev x{x},x24'); T(g, 'bfi', 'bfi x{x},x24,#3,#5'); T(g, 'ubfx', 'ubfx x{x},x24,#3,#5')
T(g, 'mov x,x', 'mov x{x},x24'); L(g, 'mov x,x', 'mov x9,x10\nmov x10,x9', 12, 2); T(g, 'nop', 'nop'); T(g, 'crc32cx', 'crc32cx w{x},w24,x25'); L(g, 'crc32cx', 'crc32cx w9,w9,x25')
R(g, 'crc32cx x6 + mul x6', "\n".join(f"crc32cx w{9+k},w24,x25\nmul x{15+k},x24,x25" for k in range(6)), 12)
R(g, 'umulh x6 + add x18', "\n".join(f"umulh x{9+k},x24,x25\nadd x{15+k},x24,x25\nadd x{16+k%5},x24,x25\nadd x{17+k%4},x24,x25" for k in range(6)), 24)
# ---- branches
g = 'branch'
R(g, 'b to next (taken)', "\n".join(f"b {100+k}f\n{100+k}:" for k in range(16)), 16)
R(g, 'cbz not taken', "\n".join(f"cbz x24,{100+k}f\n{100+k}:" for k in range(16)), 16)
R(g, 'cmp+b.ne not taken', "\n".join(f"cmp x24,x24\nb.ne {100+k}f\n{100+k}:" for k in range(16)), 16)
R(g, 'bl + ret', "\n".join(["bl 98f"] * 8) + "\nb 99f\n98: ret\n99:", 8)
# ---- memory
g = 'memory'
for n, t in (('ldr x', 'ldr x{x},[x0,#{o}]'), ('ldp x,x', 'ldp x9,x10,[x0,#{o}]'), ('ldr q', 'ldr q{i},[x0,#{o}]'), ('ldp q,q', 'ldp q8,q9,[x0,#{o}]'), ('ldp q,q, address 8 mod 16', 'ldp q8,q9,[x5,#{o}]'), ('ldp q,q, address 1 mod 16', 'ldp q8,q9,[x6,#{o}]'),
             ('ldr q unaligned', 'ldur q{i},[x6,#1]'), ('ld1 {4x16b}', 'ld1 {{v8.16b-v11.16b}},[x0]'), ('ld1d z', 'ld1d z{i}.d,p0/z,[x0]'), ('ldr z', 'ldr z{i},[x0]'), ('str x', 'str x24,[x0,#{o}]'), ('stp x,x', 'stp x24,x25,[x0,#{o}]'), ('str q', 'str q0,[x0,#{o}]'), ('stp q,q', 'stp q0,q1,[x0,#{o}]'), ('st1d z', 'st1d z0.d,p0,[x0]'), ('stnp q,q', 'stnp q0,q1,[x0,#{o}]')):
    T(g, n, t)
L(g, 'ldr x pointer chase', 'ldr x1,[x1]'); L(g, 'ldr x,[x,x]', 'ldr x9,[x1,x9]'); L(g, 'ldr x,[x,x,lsl #3]', 'ldr x9,[x1,x9,lsl #3]')
R(g, 'str x -> ldr x (forwarded, round trip)', "\n".join(["str x9,[x0]\nldr x9,[x0]"] * 8), 8)
R(g, 'stp x,x -> ldr q -> fmov (forward)', "\n".join(["stp x9,x10,[x0]\nldr q8,[x0]\nfmov x9,d8"] * 8), 8)
R(g, 'str q -> ldr x high half (forward)', "\n".join(["fmov d8,x9\nstr q8,[x0]\nldr x9,[x0,#8]"] * 8), 8)
R(g, 'str x,str x -> ldr q (two stores into one load)', "\n".join(["str x9,[x0]\nstr x9,[x0,#8]\nldr q8,[x0]\nfmov x9,d8"] * 8), 8)
R(g, 'st1d z -> ldp x (forward)', "\n".join(["insr z8.d,x9\nst1d z8.d,p0,[x0]\nldr x9,[x0]"] * 8), 8)
R(g, 'dc zva', "\n".join(["dc zva,x0"] * 8), 8)
R(g, 'prfm pldl1keep hit', "\n".join(["prfm pldl1keep,[x0]"] * 16), 16)
# ---- atomics
g = 'atomics'
for n, t in (('ldadd (relaxed)', 'ldadd x24,x9,[x0]'), ('ldaddal', 'ldaddal x24,x9,[x0]'), ('ldaddal w', 'ldaddal w24,w9,[x0]'), ('swpal', 'swpal x24,x9,[x0]'), ('casal success or fail', 'casal x9,x24,[x0]'), ('ldsetal', 'ldsetal x24,x9,[x0]'), ('ldclral', 'ldclral x24,x9,[x0]'), ('ldeoral', 'ldeoral x24,x9,[x0]'), ('ldsetalb', 'ldsetalb w24,w9,[x0]'), ('stadd', 'stadd x24,[x0]'), ('staddl', 'staddl x24,[x0]'),
             ('caspal', 'caspal x10,x11,x12,x13,[x0]'), ('ldar', 'ldar x9,[x0]'), ('ldapr', 'ldapr x9,[x0]'), ('stlr', 'stlr x24,[x0]'), ('ldxr+stxr', 'ldxr x9,[x0]\nstxr w10,x9,[x0]'), ('ldaxr+stlxr', 'ldaxr x9,[x0]\nstlxr w10,x9,[x0]'), ('ldaxr+add+stlxr+cbnz', 'ldaxr x9,[x0]\nadd x9,x9,x24\nstlxr w10,x9,[x0]\ncbnz w10,99f'),
             ('ldaxp+stlxp', 'ldaxp x9,x10,[x0]\nstlxp w11,x9,x10,[x0]'), ('ldxp', 'ldxp x9,x10,[x0]'), ('ldp x,x (16-byte atomic with uscat)', 'ldp x9,x10,[x0]'), ('dmb ish', 'dmb ish'), ('dmb ishld', 'dmb ishld'), ('dmb ishst', 'dmb ishst'), ('dsb ish', 'dsb ish'), ('isb', 'isb'), ('sb', 'sb'), ('clrex', 'clrex'),
             ('str + dmb ish', 'str x24,[x0]\ndmb ish'), ('str + dmb ishst', 'str x24,[x0]\ndmb ishst'), ('stlr+ldar', 'stlr x24,[x0]\nldar x9,[x0]'), ('stlr+ldapr', 'stlr x24,[x0]\nldapr x9,[x0]')):
    I.append((g, 'body', n, 8, "\n".join([t] * 8) + ("\n99:" if '99f' in t else "")))
g = 'system'
for n, t in (('mrs cntvct_el0', 'mrs x9,cntvct_el0'), ('isb + mrs cntvct_el0', 'isb\nmrs x9,cntvct_el0'), ('mrs cntvctss_el0 (ECV)', 'mrs x9,s3_3_c14_c0_6'), ('mrs tpidr_el0', 'mrs x9,tpidr_el0'), ('mrs rndr', 'mrs x9,s3_3_c2_c4_0'), ('mrs nzcv', 'mrs x9,nzcv'), ('mrs fpcr', 'mrs x9,fpcr'), ('mrs ctr_el0', 'mrs x9,ctr_el0'), ('yield', 'yield'), ('dgh', 'hint #6'), ('cfinv', 'cfinv'), ('rmif', 'rmif x24,#0,#2')):
    I.append((g, 'body', n, 4, "\n".join([t] * 4)))
# ---- NEON
g = 'neon'
for n, t in (('eor', 'eor v{i}.16b,v0.16b,v1.16b'), ('add.2d', 'add v{i}.2d,v0.2d,v1.2d'), ('ext', 'ext v{i}.16b,v0.16b,v1.16b,#3'), ('tbl1', 'tbl v{i}.16b,{{v0.16b}},v1.16b'), ('tbl2', 'tbl v{i}.16b,{{v0.16b,v1.16b}},v2.16b'), ('tbl4', 'tbl v{i}.16b,{{v0.16b-v3.16b}},v4.16b'), ('tbx1', 'tbx v{i}.16b,{{v0.16b}},v1.16b'), ('bsl', 'bsl v{i}.16b,v0.16b,v1.16b'), ('bit', 'bit v{i}.16b,v0.16b,v1.16b'),
             ('cmeq', 'cmeq v{i}.16b,v0.16b,v1.16b'), ('cmhi.2d', 'cmhi v{i}.2d,v0.2d,v1.2d'), ('cmtst', 'cmtst v{i}.16b,v0.16b,v1.16b'), ('shl', 'shl v{i}.4s,v0.4s,#3'), ('sri', 'sri v{i}.4s,v0.4s,#3'), ('sli', 'sli v{i}.4s,v0.4s,#3'), ('usra', 'usra v{i}.2d,v0.2d,#3'), ('ushl', 'ushl v{i}.2d,v0.2d,v1.2d'), ('rev32.16b', 'rev32 v{i}.16b,v0.16b'), ('rbit', 'rbit v{i}.16b,v0.16b'), ('cnt', 'cnt v{i}.16b,v0.16b'),
             ('uzp1', 'uzp1 v{i}.4s,v0.4s,v1.4s'), ('trn1.2d', 'trn1 v{i}.2d,v0.2d,v1.2d'), ('addp.16b', 'addp v{i}.16b,v0.16b,v1.16b'), ('umaxp.16b', 'umaxp v{i}.16b,v0.16b,v1.16b'), ('umaxv.16b', 'umaxv b{i},v0.16b'), ('uminv.16b', 'uminv b{i},v0.16b'), ('addv.16b', 'addv b{i},v0.16b'), ('shrn #4', 'shrn v{i}.8b,v0.8h,#4'), ('uaddlp', 'uaddlp v{i}.8h,v0.16b'), ('udot.4s', 'udot v{i}.4s,v0.16b,v1.16b'),
             ('mul.4s', 'mul v{i}.4s,v0.4s,v1.4s'), ('umull.2d', 'umull v{i}.2d,v0.2s,v1.2s'), ('umlal.2d', 'umlal v{i}.2d,v0.2s,v1.2s'), ('umlal2.2d', 'umlal2 v{i}.2d,v0.4s,v1.4s'), ('mla.4s', 'mla v{i}.4s,v0.4s,v1.4s'), ('mul.8h', 'mul v{i}.8h,v0.8h,v1.8h'), ('fmov d,x', 'fmov d{i},x24'), ('fmov x,d', 'fmov x{x},d0'), ('ins d[1],x', 'mov v{i}.d[1],x24'), ('umov x,d[1]', 'mov x{x},v0.d[1]'), ('dup.2d x', 'dup v{i}.2d,x24'),
             ('movi #0', 'movi v{i}.2d,#0'), ('mov v,v', 'mov v{i}.16b,v0.16b'), ('fmadd d', 'fmadd d{i},d0,d1,d2'), ('fdiv d', 'fdiv d{i},d0,d1'), ('fdiv.2d', 'fdiv v{i}.2d,v0.2d,v1.2d'), ('fsqrt d', 'fsqrt d{i},d0'), ('frintm d', 'frintm d{i},d0'), ('fmaxnm d', 'fmaxnm d{i},d0,d1'), ('smmla', 'smmla v{i}.4s,v0.16b,v1.16b'), ('bfmmla', 'bfmmla v{i}.4s,v0.8h,v1.8h'), ('bfdot', 'bfdot v{i}.4s,v0.8h,v1.8h')):
    T(g, n, t, 24)
for n, t, d in (('eor', 'eor v8.16b,v8.16b,v1.16b', 1), ('add.2d', 'add v8.2d,v8.2d,v1.2d', 1), ('ext', 'ext v8.16b,v8.16b,v8.16b,#3', 1), ('tbl1', 'tbl v8.16b,{v0.16b},v8.16b', 1), ('tbl2', 'tbl v8.16b,{v0.16b,v1.16b},v8.16b', 1), ('tbl4', 'tbl v8.16b,{v0.16b-v3.16b},v8.16b', 1), ('umaxv.16b -> umov', 'umaxv b8,v8.16b', 1), ('fmov x,d -> fmov d,x (round trip)', 'fmov x9,d8\nfmov d8,x9', 1), ('umull.2d', 'umull v8.2d,v8.2s,v1.2s', 1),
                ('mov v,v', 'mov v8.16b,v9.16b\nmov v9.16b,v8.16b', 2), ('fmadd d (accumulator)', 'fmadd d8,d1,d2,d8', 1), ('fmadd d (factor)', 'fmadd d8,d8,d1,d2', 1), ('fdiv d', 'fdiv d8,d8,d1', 1), ('fsqrt d', 'fsqrt d8,d8', 1), ('shl', 'shl v8.4s,v8.4s,#1', 1), ('smmla (acc)', 'smmla v8.4s,v0.16b,v1.16b', 1), ('cmeq.16b', 'cmeq v8.16b,v8.16b,v1.16b', 1)):
    L(g, n, t, 12, d)
R(g, 'cmp vector -> umaxv -> fmov -> cbz', "\n".join([f"cmeq v8.16b,v8.16b,v1.16b\numaxv b8,v8.16b\nfmov x9,d8\nfmov d8,x9" for _ in range(6)]), 6)
# ---- crypto extensions
g = 'crypto'
C = {'aese+aesmc (same register)': 'aese v{i}.16b,v0.16b\naesmc v{i}.16b,v{i}.16b', 'aesd+aesimc (same register)': 'aesd v{i}.16b,v0.16b\naesimc v{i}.16b,v{i}.16b', 'aese alone': 'aese v{i}.16b,v0.16b', 'aesmc alone': 'aesmc v{i}.16b,v0.16b', 'pmull.1q': 'pmull v{i}.1q,v0.1d,v1.1d', 'pmull2.1q': 'pmull2 v{i}.1q,v0.2d,v1.2d', 'pmull.8h': 'pmull v{i}.8h,v0.8b,v1.8b',
     'eor3': 'eor3 v{i}.16b,v0.16b,v1.16b,v2.16b', 'bcax': 'bcax v{i}.16b,v0.16b,v1.16b,v2.16b', 'xar': 'xar v{i}.2d,v0.2d,v1.2d,#7', 'rax1': 'rax1 v{i}.2d,v0.2d,v1.2d', 'sha1c': 'sha1c q{i},s0,v1.4s', 'sha1h': 'sha1h s{i},s0', 'sha1su0': 'sha1su0 v{i}.4s,v0.4s,v1.4s', 'sha1su1': 'sha1su1 v{i}.4s,v0.4s', 'sha256h': 'sha256h q{i},q0,v1.4s', 'sha256h2': 'sha256h2 q{i},q0,v1.4s', 'sha256su0': 'sha256su0 v{i}.4s,v0.4s', 'sha256su1': 'sha256su1 v{i}.4s,v0.4s,v1.4s',
     'sha512h': 'sha512h q{i},q0,v1.2d', 'sha512h2': 'sha512h2 q{i},q0,v1.2d', 'sha512su0': 'sha512su0 v{i}.2d,v0.2d', 'sha512su1': 'sha512su1 v{i}.2d,v0.2d,v1.2d', 'sm3ss1': 'sm3ss1 v{i}.4s,v0.4s,v1.4s,v2.4s', 'sm3tt1a': 'sm3tt1a v{i}.4s,v0.4s,v1.s[0]', 'sm3tt2a': 'sm3tt2a v{i}.4s,v0.4s,v1.s[0]', 'sm3tt1b': 'sm3tt1b v{i}.4s,v0.4s,v1.s[0]', 'sm3tt2b': 'sm3tt2b v{i}.4s,v0.4s,v1.s[0]', 'sm3partw1': 'sm3partw1 v{i}.4s,v0.4s,v1.4s', 'sm3partw2': 'sm3partw2 v{i}.4s,v0.4s,v1.4s',
     'sm4e': 'sm4e v{i}.4s,v0.4s', 'sm4ekey': 'sm4ekey v{i}.4s,v0.4s,v1.4s'}
for n, t in C.items():
    T(g, n, t, 16)
for n, t in (('aese+aesmc', 'aese v8.16b,v0.16b\naesmc v8.16b,v8.16b'), ('aesd+aesimc', 'aesd v8.16b,v0.16b\naesimc v8.16b,v8.16b'), ('aese alone', 'aese v8.16b,v0.16b'), ('pmull.1q', 'pmull v8.1q,v8.1d,v1.1d'), ('eor3', 'eor3 v8.16b,v8.16b,v1.16b,v2.16b'), ('xar', 'xar v8.2d,v8.2d,v1.2d,#7'), ('sha256h', 'sha256h q8,q0,v1.4s'), ('sha512h', 'sha512h q8,q0,v1.2d'), ('sm3ss1', 'sm3ss1 v8.4s,v8.4s,v1.4s,v2.4s'), ('sm3tt1a', 'sm3tt1a v8.4s,v0.4s,v1.s[0]'), ('sm3tt2a', 'sm3tt2a v8.4s,v0.4s,v1.s[0]'), ('sm3ss1+tt1a+tt2a round', 'sm3ss1 v5.4s,v8.4s,v1.4s,v9.4s\nshl v1.4s,v1.4s,#1\nsm3tt1a v8.4s,v5.4s,v2.s[0]\nsm3tt2a v9.4s,v5.4s,v3.s[0]'),
             ('sm3partw1', 'sm3partw1 v8.4s,v0.4s,v1.4s'), ('sm4e', 'sm4e v8.4s,v0.4s'), ('sm4ekey', 'sm4ekey v8.4s,v8.4s,v1.4s'), ('sm4e -> eor', 'sm4e v8.4s,v0.4s\neor v8.16b,v8.16b,v1.16b'), ('pmull -> eor', 'pmull v8.1q,v8.1d,v1.1d\neor v8.16b,v8.16b,v2.16b')):
    L(g, n, t, 8)
# which units are shared: 8 copies of A next to 8 of B; the time of the slower alone means separate units, the sum means the same unit
g = 'shared units'
def M(n, a, b, m=8):
    f = lambda t, k, q: t.format(i=8 + (2 * k + q) % 22, x=9 + k % 14)
    R(g, n, "\n".join(f(a, k, 0) + "\n" + f(b, k, 1) for k in range(m)), m)
AES = C['aese+aesmc (same register)']
for a, b in (('pmull.1q', 'eor3'), ('pmull.1q', 'sm4e'), ('pmull.1q', 'sha256h'), ('pmull.1q', 'sm3tt1a'), ('sm4e', 'eor3'), ('sm4e', 'sm3tt1a'), ('sm3tt1a', 'sm3ss1'), ('sm3tt1a', 'sm3tt2a'), ('sm3tt1a', 'sm3partw1'), ('sm3tt1a', 'eor3'), ('sm3tt1a', 'xar'), ('sm3tt1a', 'sha256su1'), ('sha256h', 'sha256su0'), ('sha256h', 'sha256su1'), ('sha512h', 'eor3'), ('eor3', 'xar')):
    M(a + ' + ' + b, C[a], C[b])
for b in ('pmull.1q', 'eor3', 'sm4e', 'sm3tt1a', 'sha256h'):
    M('aese+aesmc + ' + b, AES, C[b])
for n, b in (('eor', 'eor v{i}.16b,v0.16b,v1.16b'), ('mul.4s', 'mul v{i}.4s,v0.4s,v1.4s'), ('umull.2d', 'umull v{i}.2d,v0.2s,v1.2s'), ('mul x', 'mul x{x},x24,x25'), ('shl.4s', 'shl v{i}.4s,v0.4s,#3'), ('tbl1', 'tbl v{i}.16b,{{v0.16b}},v1.16b')):
    M('pmull.1q + ' + n, C['pmull.1q'], b)
    M('aese+aesmc + ' + n, AES, b)
M('mul.4s + tbl1', 'mul v{i}.4s,v0.4s,v1.4s', 'tbl v{i}.16b,{{v0.16b}},v1.16b')
M('sve mul.d + sve umulh.d', 'mul z{i}.d,p0/m,z{i}.d,z1.d', 'umulh z{i}.d,p0/m,z{i}.d,z1.d')
M('sve mul.d + mul x', 'mul z{i}.d,p0/m,z{i}.d,z1.d', 'mul x{x},x24,x25')
M('sve mul.d + neon umull.2d', 'mul z{i}.d,p0/m,z{i}.d,z1.d', 'umull v{i}.2d,v0.2s,v1.2s')
M('sve mul.d + sve add.d', 'mul z{i}.d,p0/m,z{i}.d,z1.d', 'add z{i}.d,z0.d,z1.d')
# ---- SVE
g = 'sve'
for n, t in (('add.d', 'add z{i}.d,z0.d,z1.d'), ('eor.d', 'eor z{i}.d,z0.d,z1.d'), ('sel.d', 'sel z{i}.d,p1,z0.d,z1.d'), ('mul.d', 'mul z{i}.d,p0/m,z{i}.d,z1.d'), ('umulh.d', 'umulh z{i}.d,p0/m,z{i}.d,z1.d'), ('mla.d', 'mla z{i}.d,p0/m,z0.d,z1.d'), ('mad.d', 'mad z{i}.d,p0/m,z0.d,z1.d'), ('mul.s', 'mul z{i}.s,p0/m,z{i}.s,z1.s'), ('cmpeq.b', 'cmpeq p{p}.b,p0/z,z0.b,z1.b'), ('cmphi.d', 'cmphi p{p}.d,p0/z,z0.d,z1.d'), ('ext', 'ext z{i}.b,z{i}.b,z1.b,#8'), ('insr x', 'insr z{i}.d,x24'), ('tbl.b', 'tbl z{i}.b,{{z0.b}},z1.b'),
             ('splice.d', 'splice z{i}.d,p1,z{i}.d,z1.d'), ('compact.d', 'compact z{i}.d,p1,z0.d'), ('lastb x', 'lastb x{x},p0,z0.d'), ('dup.d x', 'dup z{i}.d,x24'), ('cntp', 'cntp x{x},p0,p1.b'), ('ptest', 'ptest p0,p1.b'), ('brkb', 'brkb p{p}.b,p0/z,p1.b'), ('whilelo.b', 'whilelo p{p}.b,x24,x25'), ('ptrue', 'ptrue p{p}.b'), ('and p', 'and p{p}.b,p0/z,p1.b,p2.b'), ('rev.d', 'rev z{i}.d,z0.d'), ('zip1.d', 'zip1 z{i}.d,z0.d,z1.d'), ('uunpklo.d', 'uunpklo z{i}.d,z0.s'), ('lsr.d imm', 'lsr z{i}.d,z0.d,#7'), ('lsr.d reg', 'lsr z{i}.d,p0/m,z{i}.d,z1.d'),
             ('fexpa.d', 'fexpa z{i}.d,z0.d'), ('ftmad.d', 'ftmad z{i}.d,z{i}.d,z1.d,#3'), ('fmla.d', 'fmla z{i}.d,p0/m,z0.d,z1.d'), ('fdiv.d', 'fdiv z{i}.d,p0/m,z{i}.d,z1.d'), ('udot.s', 'udot z{i}.s,z0.b,z1.b'), ('smmla', 'smmla z{i}.s,z0.b,z1.b'), ('ldff1b', 'ldff1b z{i}.b,p0/z,[x0]'), ('ld1b partial predicate', 'ld1b z{i}.b,p1/z,[x0]'), ('ld1rqd', 'ld1rqd z{i}.d,p0/z,[x0]'), ('st1b partial predicate', 'st1b z0.b,p1,[x0]'), ('ld2d', 'ld2d {{z8.d,z9.d}},p0/z,[x0]'), ('rdffr', 'rdffr p{p}.b')):
    T(g, n, t, 14)
for n, t in (('add.d', 'add z8.d,z8.d,z1.d'), ('mul.d', 'mul z8.d,p0/m,z8.d,z1.d'), ('umulh.d', 'umulh z8.d,p0/m,z8.d,z1.d'), ('mla.d (acc)', 'mla z8.d,p0/m,z0.d,z1.d'), ('ext', 'ext z8.b,z8.b,z1.b,#8'), ('tbl.b', 'tbl z8.b,{z0.b},z8.b'), ('insr x', 'insr z8.d,x24'), ('fexpa.d', 'fexpa z8.d,z8.d'), ('fmla.d (acc)', 'fmla z8.d,p0/m,z0.d,z1.d'), ('sel.d', 'sel z8.d,p1,z8.d,z1.d'), ('lsr.d', 'lsr z8.d,z8.d,#1')):
    L(g, n, t, 8)
R(g, 'cmpeq -> cntp -> dup (round trip)', "\n".join(["cmpeq p1.b,p0/z,z8.b,z1.b\ncntp x9,p0,p1.b\ndup z8.b,w9"] * 6), 6)
R(g, 'cmpeq -> ptest -> cset -> dup (round trip)', "\n".join(["cmpeq p1.b,p0/z,z8.b,z1.b\ncset x9,ne\ndup z8.b,w9"] * 6), 6)
R(g, 'whilelo -> b.first chain (add, whilelo, b)', "\n".join(["add x9,x9,x24\nwhilelo p1.b,x9,x25\ncset x10,mi\nadd x9,x9,x10"] * 6), 6)

SKIP = set()
def build():
    out = ['#define _GNU_SOURCE', '#include <stdint.h>', '#include <stdio.h>', '#include <signal.h>', '#include <setjmp.h>', '#include <string.h>',
           'static uint64_t buf[8192] __attribute__((aligned(4096)));', 'static sigjmp_buf jb; static void ill(int s){siglongjmp(jb,1);}',
           'static inline uint64_t now(void){uint64_t t;__asm__ volatile("isb\\nmrs %0,cntvct_el0":"=r"(t));return t;}', 'typedef uint64_t (*fn)(uint64_t);']
    clob = ','.join(f'"x{r}"' for r in list(range(0, 2)) + [5, 6] + list(range(9, 26))) + ',' + ','.join(f'"v{r}"' for r in range(32)) + ',"x30","cc","memory"'
    # the counter runs at 100 MHz, so an item runs about 40 us per try
    for k, (g, kind, n, ops, body) in enumerate(I):
        body = body.replace('\n', '\\n')
        out.append('__attribute__((noinline,aligned(64))) static uint64_t f%d(uint64_t n){uint64_t t=now();__asm__ volatile("mov x0,%%1\\nstr x0,[x0,#2048]\\nadd x1,x0,#2048\\nstr x1,[x1]\\nadd x5,x0,#8\\nadd x6,x0,#1\\nmov x24,#1\\nmov x25,#77\\nmov x9,#0\\nmov x10,#0\\nmov x11,#0\\nmov x12,#0\\nmov x13,#0\\nmov x23,#5\\nptrue p0.b\\nptrue p1.d,vl2\\nptrue p2.b\\nmovi v0.16b,#1\\nmovi v1.16b,#2\\nmovi v2.16b,#3\\nmovi v3.16b,#4\\nmovi v4.16b,#5\\nfmov v5.2d,#1.0\\nmovi v8.2d,#0\\nstr xzr,[x1,#8]\\n%s.p2align 6\\n1:\\n%s\\nsubs %%0,%%0,#1\\nb.ne 1b\\n":"+r"(n):"r"(buf):%s);return now()-t;}'
                   % (k, 'mov x9,#0\\n' if 1 else '', body.replace('%', '%%'), clob + ',"p0","p1","p2","p3","p4","p5","p6","p7"'))
    out.append('__attribute__((noinline,aligned(64))) static uint64_t ref(uint64_t n){uint64_t t=now(),x=0;__asm__ volatile("1:\\n' + 'add %1,%1,#1\\n' * 64 + 'subs %0,%0,#1\\nb.ne 1b\\n":"+r"(n),"+r"(x)::"cc");return now()-t;}')
    out.append('static fn F[]={' + ','.join(f'f{k}' for k in range(len(I))) + '};')
    out.append('''int main(void){struct sigaction a;memset(&a,0,sizeof a);a.sa_handler=ill;a.sa_flags=SA_NODEFER;sigaction(SIGILL,&a,0);sigaction(SIGBUS,&a,0);sigaction(SIGSEGV,&a,0);
for(unsigned k=0;k<sizeof F/sizeof*F;k++){if(sigsetjmp(jb,1)){printf("%u ill\\n",k);continue;}
double best=1e9;uint64_t n=16;while(F[k](n)<2000&&n<(1<<22))n*=2;
for(int r=0;r<9;r++){uint64_t c=ref(1500);uint64_t t=F[k](n);uint64_t c2=ref(1500);if(c2<c)c=c2;double cyc=(double)t/n/((double)c/(1500*64));if(cyc<best)best=cyc;}
printf("%u %.4f\\n",k,best);}return 0;}''')
    return "\n".join(out)
src = 'probe.c'
open(src, 'w').write(build())
M_ = '-march=armv8.6-a+sve+sha3+sm4+aes+sha2+crc+bf16+i8mm+rng+flagm+sb+rcpc+lse+fp16'
p = subprocess.run(['gcc', '-O1', '-w', M_, '-o', 'probe', src], capture_output=True, text=True)
if p.returncode:
    print(p.stderr[:6000]); sys.exit(1)
core = sys.argv[1] if len(sys.argv) > 1 else '5'
o = subprocess.run(['taskset', '-c', core, './probe'], capture_output=True, text=True).stdout.split('\n')
res = []
for l in o:
    if not l: continue
    k, v = l.split()
    g, kind, n, ops, body = I[int(k)]
    # the loop itself: subs+b.ne run in parallel with the body
    res.append([g, {'tp': '吞吐倒数', 'lat': '延迟', 'body': '整段'}[kind], n, None if v == 'ill' else round(float(v) / ops, 3)])
json.dump(res, open('probe.json', 'w'), ensure_ascii=False)
for r in res: print(*r, sep='|')
