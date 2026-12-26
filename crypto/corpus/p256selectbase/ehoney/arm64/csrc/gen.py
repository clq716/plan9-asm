#!/usr/bin/env python3
"""Prints a constant-time selection from a table of P-256 points in Go assembly.

usage: python3 csrc/gen.py select | selectSlice | selectLimit | affine | affine32 | base > X_arm64.s

Every quadword of the table is loaded. The Kunpeng 920B loads two pairs of quadwords per cycle if a pair is
aligned to 32 bytes and takes twice as long otherwise. A table on a goroutine stack is only 8-byte aligned, so
the functions for such tables have one version for each alignment.
TBL on two registers picks one of two entries, or zero if its index vector is out of range: one instruction for
32 bytes of the table. The index vector moves on by two entries from pair to pair; it repeats after 16 entries,
so 16 entries form a group. EOR3 joins the results of a group."""
import re, sys

# ---- a small scheduler: virtual registers x[name], v[name], q[name], d[name] in GNU syntax, printed as Go assembly
TOK = re.compile(r'\b([xwvqd])\[([\w.]+)\]')
SETS = {'adds', 'subs', 'adcs', 'sbcs', 'cmp', 'cmn', 'ands', 'tst'}          # write the flags
READS = {'adcs', 'sbcs', 'adc', 'sbc', 'csel', 'cset', 'csetm'}               # read them
NODST = {'str', 'stp', 'cmp', 'cmn', 'tst'}
KEEPS = {'bit', 'bif', 'bsl', 'eor3k'}                                        # also read their destination; eor3k d, a, b: d ^= a ^ b

class Ins:
    def __init__(s, t, i):
        s.t, s.i, s.op = t, i, t.split()[0]
        names = [m[2] for m in TOK.finditer(t)]
        n = 0 if s.op in NODST else 2 if s.op == 'ldp' else 1
        s.defs, s.uses = names[:n], names if s.op in KEEPS else names[n:]
        vec = bool(re.search(r'\b[vqd]\[|\b[vqd]\d', t))
        s.load, s.store = s.op in ('ldr', 'ldp'), s.op in ('str', 'stp')
        s.uops = 2 if s.op == 'ldp' and vec else 1
        s.unit = ('L' if s.load else 'S' if s.store else 'X' if s.op[:4] == 'eor3' else 'V' if vec else
                  'M' if s.op in ('mul', 'umulh', 'madd') else 'F' if s.op in SETS else 'A')
        s.lat = (6 if vec else 4) if s.load else 3 if s.unit == 'M' or s.op == 'dup' else 2 if vec or re.search(r', (lsl|lsr) #', t) else 1

class Prog:
    """Instructions in single assignment form with their dependencies."""
    def __init__(s, text):
        s.pair, s.ins = {}, []
        for l in text:
            if l.startswith('#pair'): a, b = l.split()[1:]; s.pair[a] = b       # b must follow a in the register file
            else: s.ins.append(Ins(l, len(s.ins)))
        cur, cnt, s.same = {}, {}, {}
        for x in s.ins:
            u = [cur.get(n, n + '.0') for n in x.uses]
            for n in x.defs: cnt[n] = cnt.get(n, 0) + 1; cur[n] = f'{n}.{cnt[n]}'
            d = [cur[n] for n in x.defs]
            if x.op in KEEPS: s.same[d[0]] = u[0]
            new = iter(d + (u[1:] if x.op in KEEPS else u))
            x.t = TOK.sub(lambda m: f'{m[1]}[{next(new)}]', x.t)
            x.defs, x.uses = d, u
        s.pair = {f'{a}.{k}': f'{b}.{k}' for a, b in s.pair.items() for k in range(1, cnt.get(a, 0) + 1)}
        n = len(s.ins); s.pred, s.succ = [set() for _ in s.ins], [set() for _ in s.ins]
        where, readers, s.chain, c, flags, loads = {}, {}, [None] * n, -1, None, []
        for i, x in enumerate(s.ins):
            for u in x.uses:
                if u in where: s.pred[i].add(where[u])
            for d in x.defs:
                where[d] = i
                if d in s.same: s.pred[i].update(readers.get(s.same[d], []))
            for u in x.uses: readers.setdefault(u, []).append(i)
            if x.op in SETS and x.op not in READS: c += 1
            if x.op in SETS or x.op in READS: s.chain[i] = c
            if x.op in READS: s.pred[i].add(flags)
            if x.op in SETS: flags = i
            if x.load: loads.append(i)
            if x.store: s.pred[i].update(loads)                                # the result may overlap the inputs
            s.pred[i].discard(i)
        for i in range(n):
            for p in s.pred[i]: s.succ[p].add(i)
        behind = [set() for _ in s.ins]                                        # flag chains an instruction depends on
        for i in range(n):
            for p in s.pred[i]: behind[i] |= behind[p] | ({s.chain[p]} - {None})
        s.need = {k: set().union(*[behind[i] for i in range(n) if s.chain[i] == k]) - {k} for k in range(c + 1)}
        s.path = [0] * n
        for i in reversed(range(n)): s.path[i] = s.ins[i].lat + max([s.path[j] for j in s.succ[i]], default=0)

    def schedule(s, pull, live, cap, window=999):
        """Issue order of a machine with six slots per cycle and the units in cap. pull: weight of the original order against
        the critical path; live: values in registers; window: how far an instruction may move ahead of the oldest waiting one."""
        n = len(s.ins); left = [len(p) for p in s.pred]; ready = [0] * n
        avail, out, cyc, idle = [i for i in range(n) if not left[i]], [], 0, 0
        todo = {k: s.chain.count(k) for k in s.need}; owner, uses = None, {}
        for x in s.ins:
            for u in x.uses: uses[u] = uses.get(u, 0) + 1
        inuse = 0
        while len(out) < n:
            used, slots, any_ = dict.fromkeys(cap, 0), 0, False
            oldest = min(set(range(n)) - set(out))
            while True:
                pick = None
                for i in sorted(avail, key=lambda i: pull * i - s.path[i]):
                    x, c = s.ins[i], s.chain[i]
                    if ready[i] > cyc or i > oldest + window or slots + x.uops > 6 or used[x.unit] >= cap[x.unit]: continue
                    if x.unit in 'MF' and used['M'] + used['F'] >= 3 or x.unit in 'VX' and used['V'] + used['X'] >= 4: continue
                    if c is not None and x.op in SETS and x.op not in READS and (owner is not None or any(todo[k] for k in s.need[c])): continue
                    gone = sum(1 for u in set(x.uses) if uses[u] == x.uses.count(u))
                    if inuse + len(x.defs) - gone > live and len(x.defs) > gone and idle < 40: continue
                    pick = i; break
                if pick is None: break
                x, c = s.ins[pick], s.chain[pick]; avail.remove(pick); out.append(pick); any_ = True
                slots += x.uops; used[x.unit] += 1
                if c is not None:
                    owner = c; todo[c] -= 1
                    if not todo[c]: owner = None
                for u in x.uses:
                    uses[u] -= 1
                    if not uses[u] and not u.endswith('.0'): inuse -= 1
                inuse += sum(1 for d in x.defs if uses.get(d))
                for j in s.succ[pick]:
                    left[j] -= 1; ready[j] = max(ready[j], cyc + x.lat)
                    if not left[j]: avail.append(j)
            cyc += 1; idle = 0 if any_ else idle + 1
            if idle > 60: return None
        return out

    def allocate(s, order, pool, fixed, hold=()):
        """Physical registers in the given order. fixed: registers set before this block and kept; hold: names that are live after it."""
        kind = {m[2]: 'x' if m[1] in 'xw' else 'v' for x in s.ins for m in TOK.finditer(x.t)}
        last = {u: k for k, i in enumerate(order) for u in s.ins[i].uses}
        free, reg, held, out = {k: sorted(v) for k, v in pool.items()}, {f'{n}.0': r for n, r in fixed.items()}, {}, []
        first = {b: a for a, b in s.pair.items()}
        for k, i in enumerate(order):
            x = s.ins[i]; use = {u: reg[u] for u in x.uses}
            for u in dict.fromkeys(x.uses):
                if last[u] == k and not u.endswith('.0') and not (x.defs and s.same.get(x.defs[0]) == u): free[kind[u]].append(use[u])
            for d in x.defs:
                f = sorted(free[kind[d]])
                if d in s.same: reg[d] = use[s.same[d]]; continue
                if d in held: reg[d] = held.pop(d); continue
                if d in s.pair or d in first:
                    lo = [r for r in f if r + 1 in f]
                    if not lo: return None
                    r = min(lo, key=lambda r: (r % 2, r)); two = (r, r + 1) if d in s.pair else (r + 1, r)
                    reg[d] = two[0]; held[s.pair.get(d) or first[d]] = two[1]
                    free[kind[d]] = [q for q in f if q not in two]
                    continue
                if not f: return None
                r = next((r for r in f if s.pair and r ^ 1 not in f), f[-1] if s.pair else free[kind[d]][0])
                free[kind[d]].remove(r); reg[d] = r
            now = {**use, **{d: reg[d] for d in x.defs}}
            for d in x.defs:
                if d not in last and d.split('.')[0] not in hold: free[kind[d]].append(reg[d])
            out.append(TOK.sub(lambda m: m[1] + str(now[m[2]]), x.t))
        s.reg = reg
        return out

def go(line):
    """One instruction from GNU to Go syntax."""
    op, _, rest = line.partition(' ')
    a = [x.strip() for x in re.findall(r'\{[^}]*\}|\[[^\]]*\]|[^,\s][^,]*', rest)]
    def r(x):
        m = re.fullmatch(r'v(\d+)\.(\d+)([bhsd])', x)
        if m: return f'V{m[1]}.{m[3].upper()}{m[2]}'
        m = re.fullmatch(r'v(\d+)\.d\[(\d)\]', x)
        if m: return f'V{m[1]}.D[{m[2]}]'
        if x.startswith('{'): return '[' + ', '.join(r(y.strip()) for y in x[1:-1].split(',')) + ']'
        if x.startswith('['):
            y = [z.strip() for z in x[1:-1].split(',')]
            return (y[1][1:] if len(y) > 1 and y[1] != '#0' else '') + f'({r(y[0])})'
        if x in ('xzr', 'wzr'): return 'ZR'
        if x[0] == '#': return '$' + x[1:]
        return {'x': 'R', 'w': 'R', 'q': 'F', 'd': 'F'}[x[0]] + x[1:]
    vec = rest[0] in 'vqd'
    if op == 'eor3k': op = 'eor3'; a.insert(1, a[0])
    if op == 'ldp': return f"{'FLDPQ' if vec else 'LDP'}\t{r(a[2])}, ({r(a[0])}, {r(a[1])})"
    if op == 'stp': return f"{'FSTPQ' if vec else 'STP'}\t({r(a[0])}, {r(a[1])}), {r(a[2])}"
    mem = {'q': 'FMOVQ', 'd': 'FMOVD', 'x': 'MOVD'}
    if op == 'ldr': return f'{mem[rest[0]]}\t{r(a[1])}, {r(a[0])}'
    if op == 'str': return f'{mem[rest[0]]}\t{r(a[0])}, {r(a[1])}'
    if vec:
        n = {'movi': 'VMOVI', 'sub': 'VSUB', 'add': 'VADD'}.get(op, 'V' + op.upper())
        return f'{n}\t' + ', '.join(r(x) for x in reversed(a))
    cond = {'hi': 'HI', 'cs': 'CS', 'cc': 'CC', 'ls': 'LS', 'lo': 'LO', 'hs': 'HS', 'eq': 'EQ', 'ne': 'NE'}
    if op == 'csel': return f'CSEL\t{cond[a[3]]}, {r(a[1])}, {r(a[2])}, {r(a[0])}'
    if op in ('cset', 'csetm'): return f'{op.upper()}\t{cond[a[1]]}, {r(a[0])}'
    if op in ('cmp', 'cmn'): return f'{op.upper()}\t{r(a[1])}, {r(a[0])}'
    if op == 'extr': return f'EXTR\t{r(a[3])}, {r(a[2])}, {r(a[1])}, {r(a[0])}'
    if len(a) == 4 and re.match(r'ls[lr] #', a[3]):                             # shifted operand
        return f"{op.upper()}\t{r(a[2])}{'<<' if a[3][2] == 'l' else '>>'}{a[3][5:]}, {r(a[1])}, {r(a[0])}"
    return f'{op.upper()}\t' + ', '.join(r(x) for x in reversed(a))

CAP = {'L': 2, 'S': 2, 'M': 2, 'F': 2, 'A': 4, 'V': 4, 'X': 1}

def scan(s, groups, h=0, x=0):
    """Selects entry x[idx] (1..16*groups, 0 for none) of a table at x[tab] with s quadwords per entry; result to x[res].
    x[con]: address of the constants. The table starts at 16*h + 8*x mod 32. With x the quadwords read are those at
    table-8+16*i; the first one of an entry holds the end of the previous entry in its low half and has its own index vector mx."""
    P, n, b = [], 16 * s * groups, 'x[tab]'                                    # n quadwords
    p = P.append
    p('dup v[ib].16b, w[idx]'); p('movi v[c32].16b, #32'); p('shl v[i].16b, v[ib].16b, #4')
    if groups == 1 or x: p('movi v[zero].16b, #0')
    p('ldr q[iota], [x[con]]'); p('add v[ix].16b, v[i].16b, v[iota].16b')
    if x: p('ldr q[mota], [x[con], #16]'); p('add v[mx].16b, v[i].16b, v[mota].16b'); p('sub x[b], x[tab], #8'); b = 'x[b]'
    # masks: the entry is not in this group; none2: the quadword on the border of the groups is not needed
    if groups == 1: p('cmeq v[none0].16b, v[ib].16b, v[zero].16b')
    else:
        for k, lo, cnt in [(0, 1, 16), (1, 17, 16)] + [(2, 16, 16)] * x:
            p(f'sub x[k{k}], x[idx], #{lo}'); p(f'cmp x[k{k}], #{cnt}'); p(f'csetm x[no{k}], hs'); p(f'dup v[none{k}].2d, x[no{k}]')
    for k in range(0, n * 16, 2048): p(f'add x[t{k}], x[tab], #{k + 1024 - 8 * x}')    # LDP reaches 1 KB to both sides
    at, count, terms = 0, 0, [[] for _ in range(s)]
    def load(end):
        nonlocal at
        while at < min(end, n):
            if at == 0 and x: p('ldr d[head], [x[tab]]'); p('ext v[p0].16b, v[zero].16b, v[head].16b, #8'); at = 1
            elif at % 2 == h and at + 1 < n: p(f'ldp q[p{at}], q[p{at+1}], [x[t{16*at & ~2047}], #{(16*at & 2047) - 1024}]'); at += 2
            else: p(f'ldr q[p{at}], [{b}, #{16*at}]'); at += 1
    def join(q, end):
        nonlocal count
        while len(q) > 2 or end and len(q) > 1:
            count += 1; k = min(3, len(q))
            p(f"{'eor3' if k == 3 else 'eor'} v[s{count}].16b, " + ', '.join(f'v[{y}].16b' for y in q[:k])); q[:k] = [f's{count}']
    kill = lambda new, old, mask: p(f'orr v[{new}].16b, v[{old}].16b, v[{mask}].16b')
    for e in range(8 * groups):                                                # e counts pairs of entries
        a, g, name = 2 * e * s, e // 8, {}
        for j in range(s): p(f'#pair p{a+j} p{a+s+j}')
        load(a + s)
        for m in ['ix'] + ['mx'] * x:
            name[m] = f'{m}{e}'
            if e % 8 == 0 and groups == 1: name[m] = m
            elif e % 8 == 0:
                kill(name[m], m, f'none{g}')
                if g and m == 'mx': name[m] = 'mxb'; kill('mxb', 'mx', 'none2')
            else: p(f"sub v[{m}{e}].16b, v[{m}{e-1 if e > 1 or groups > 1 else ''}].16b, v[c32].16b")
        for j in range(s):
            load(a + s + j + 1)
            m = 'mx' if x and not j else 'ix'
            if e % 8 == 7 and name[m][-1] != 'n':                              # the index bytes come round again
                kill(name[m] + 'n', name[m], f'none{g}'); name[m] += 'n'
            p(f'tbl v[t{e}_{j}].16b, {{v[p{a+j}].16b, v[p{a+s+j}].16b}}, v[{name[m]}].16b')
            terms[j].append(f't{e}_{j}'); join(terms[j], False)
    if x:                                                                      # the end of the last entry
        p(f'sub v[mxt].16b, v[mx{e}].16b, v[c32].16b'); kill('mxtn', 'mxt', f'none{g}')
        p(f'ldr d[tail], [{b}, #{16*n}]'); p('tbl v[tt].16b, {v[tail].16b}, v[mxtn].16b'); terms[0].append('tt')
    for q in terms: join(q, True)
    r = [q[0] for q in terms]
    for j in range(s):
        if x: p(f'ext v[u{j}].16b, v[{r[j]}].16b, v[{r[(j+1) % s]}].16b, #8')
        p(f"str q[{f'u{j}' if x else r[j]}], [x[res], #{16*j}]")
    return P

# measured best: weight of the program order, values in flight, window of the scheduler
ORDER = {(6, 1, 0, 0): (2, 23, 40), (6, 1, 1, 0): (1, 26, 20), (6, 1, 0, 1): (1, 26, 20), (6, 1, 1, 1): (0.3, 26, 15), (4, 2, 0, 0): (0.3, 24, 25),
         (6, 2, 0, 0): (2, 26, 40), (6, 2, 1, 0): (0.3, 24, 20), (6, 2, 0, 1): (1, 26, 15), (6, 2, 1, 1): (1, 26, 15)}

def code(s, groups, h=0, x=0):
    g = Prog(scan(s, groups, h, x)); pull, live, window = ORDER[s, groups, h, x]
    lines = g.allocate(g.schedule(pull, live, CAP, window), {'x': list(range(4, 16)), 'v': list(range(32))}, {'res': 0, 'tab': 1, 'idx': 2, 'con': 3})
    return ['\t' + go(l) for l in lines] + ['\tRET']

def valid(groups): return ['\tCMP\t$16, R2', '\tCSEL\tLS, R2, ZR, R2 // no such entry: 0'] * (groups == 1) + ['\tMOVD\t$p256Index<>(SB), R3']

def aligned(groups):
    out = valid(groups) + ['\tTBNZ\t$3, R1, odd', '\tTBNZ\t$4, R1, half', '\t// table = 0 mod 32'] + code(6, groups, 0, 0)
    out += ['', 'half: // table = 16 mod 32'] + code(6, groups, 1, 0)
    out += ['', 'odd:', '\tTBNZ\t$4, R1, odd24', '\t// table = 8 mod 32'] + code(6, groups, 0, 1)
    return out + ['', 'odd24: // table = 24 mod 32'] + code(6, groups, 1, 1)

def limit():
    return ['\tCMP\t$32, R4', '\tBNE\tother'] + aligned(2) + '''
other: // another number of entries than 32
	VDUP	R2, V0.S4
	VEOR	V1.B16, V1.B16, V1.B16 // entry number
	VMOVI	$1, V2.B16
	VUSHR	$24, V2.S4, V2.S4 // 1
	VEOR	V16.B16, V16.B16, V16.B16
	VEOR	V17.B16, V17.B16, V17.B16
	VEOR	V18.B16, V18.B16, V18.B16
	VEOR	V19.B16, V19.B16, V19.B16
	VEOR	V20.B16, V20.B16, V20.B16
	VEOR	V21.B16, V21.B16, V21.B16

loop:
	VADD	V2.S4, V1.S4, V1.S4
	VCMEQ	V0.S4, V1.S4, V3.S4
	VLD1.P	48(R1), [V4.B16, V5.B16, V6.B16]
	VLD1.P	48(R1), [V22.B16, V23.B16, V24.B16]
	VBIT	V3.B16, V4.B16, V16.B16
	VBIT	V3.B16, V5.B16, V17.B16
	VBIT	V3.B16, V6.B16, V18.B16
	VBIT	V3.B16, V22.B16, V19.B16
	VBIT	V3.B16, V23.B16, V20.B16
	VBIT	V3.B16, V24.B16, V21.B16
	SUB	$1, R4
	CBNZ	R4, loop
	VST1.P	[V16.B16, V17.B16, V18.B16], 48(R0)
	VST1	[V19.B16, V20.B16, V21.B16], (R0)
	RET'''.split('\n')

def affine(): return valid(2) + code(4, 2)

FUNCS = {
    'select': (lambda: aligned(1), 'p256Select', 'res *P256Point, table *p256Table, idx int', 24, [('res', 0), ('table', 8), ('idx', 16)]),
    'selectSlice': (lambda: aligned(1), 'p256Select', 'point, table []uint64, idx int', 56, [('point_base', 0), ('table_base', 24), ('idx', 48)]),
    'selectLimit': (limit, 'p256Select', 'res *SM2P256Point, table *p256Table, idx, limit int', 32, [('res', 0), ('table', 8), ('idx', 16), ('limit', 24)]),
    'affine': (affine, 'p256SelectAffine', 'res *p256AffinePoint, table *p256AffineTable, idx int', 24, [('res', 0), ('table', 8), ('idx', 16)]),
    'affine32': (affine, 'p256SelectAffine', 'res *p256AffinePoint, table *p256AffineTable, idx int', 24, [('res', 0), ('table', 8), ('idx', 16)]),
    'base': (affine, 'p256SelectBase', 'point, table []uint64, idx int', 56, [('point_base', 0), ('table_base', 24), ('idx', 48)]),
}
if __name__ == '__main__':
    kind = sys.argv[1]
    body, name, sig, size, args = FUNCS[kind]
    out = [f'\tMOVD\t{n}+{o}(FP), R{[0, 1, 2, 4][k]}' for k, (n, o) in enumerate(args)]
    if kind in ('selectLimit', 'affine32'): out += ['\tMOVWU\tR2, R2 // the official code compares 32 bits']
    out += body()
    two = any('16(R3)' in l for l in out)
    print(f'''// Generated by csrc/gen.py {kind}. DO NOT EDIT.

//go:build arm64

#include "textflag.h"

// Added to 16*idx in every byte this gives the TBL index of entry idx, counted from 1.{"""
// The second vector is for quadwords whose low half belongs to the entry before.""" if two else ""}
DATA p256Index<>+0x00(SB)/8, $0xf7f6f5f4f3f2f1f0
DATA p256Index<>+0x08(SB)/8, $0xfffefdfcfbfaf9f8''' + ('''
DATA p256Index<>+0x10(SB)/8, $0x0706050403020100
DATA p256Index<>+0x18(SB)/8, $0xfffefdfcfbfaf9f8''' if two else '') + f'''
GLOBL p256Index<>(SB), RODATA|NOPTR, ${32 if two else 16}

// func {name}({sig})
TEXT ·{name}(SB), NOSPLIT, $0-{size}''')
    print('\n'.join(out))
