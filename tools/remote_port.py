#!/usr/bin/env python3
"""Runs on a test machine: compiles the uploaded Go test, runs it, optionally with patched
instructions or benchmarks, and prints one JSON object. Started by port.py."""
import concurrent.futures as cf
import ctypes
import fcntl
import hashlib
import json
import os
import re
import resource
import shutil
import struct
import subprocess
import sys
import time

job = json.load(open("job.json"))
here = os.getcwd()
locks = job["work"] + "/locks"
os.makedirs(locks, exist_ok=True)
env = dict(os.environ, GOTRACEBACK="single", GOMAXPROCS="2")
if job.get("affinity"):  # inherited by everything started here except the benchmarks, which choose their core
    os.sched_setaffinity(0, job["affinity"])


libc = ctypes.CDLL(None, use_errno=True)


def no_core():
    resource.setrlimit(resource.RLIMIT_CORE, (0, 0))


def short_vectors():
    """The program started next sees 16-byte SVE vectors instead of 32."""
    no_core()
    libc.prctl(50, ctypes.c_ulong(16 | 1 << 17 | 1 << 18), 0, 0, 0)  # PR_SVE_SET_VL, inherit, on exec


def run(cmd, timeout, setup=no_core, **extra):
    while True:
        try:
            p = subprocess.run(cmd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=timeout,
                               preexec_fn=setup, env=dict(env, **extra), cwd=here)
            return p.returncode, p.stdout.decode("utf8", "replace")
        except subprocess.TimeoutExpired as e:
            return -9, (e.stdout or b"").decode("utf8", "replace") + "\nTIMEOUT"
        except OSError as e:
            if e.errno != 26:  # busy: another thread forked while this file was open for patching
                raise
            time.sleep(0.003)


class Slot:
    """One of n machine-wide slots, so parallel jobs do not overload the machine."""

    def __init__(self, kind, n):
        self.kind, self.n = kind, n

    def __enter__(self):
        while True:
            for i in range(self.n):
                f = open(f"{locks}/{self.kind}.{i}", "w")
                try:
                    fcntl.flock(f, fcntl.LOCK_EX | fcntl.LOCK_NB)
                    self.f = f
                    return i
                except OSError:
                    f.close()
            time.sleep(0.05)

    def __exit__(self, *a):
        self.f.close()


def build():
    """Compile the uploaded package to t.test; returns the error messages."""
    b = job["build"]
    home = job["work"] + "/home"  # keeps the go command away from the user's caches and settings
    os.makedirs(home, exist_ok=True)
    e = {k: v for k, v in env.items() if not k.startswith("GO")}
    e.update(HOME=home, XDG_CONFIG_HOME=home, GOCACHE=home + "/gocache", GOOS="linux", GOARCH=b["arch"], CGO_ENABLED="0", GOWORK="off", GOTOOLCHAIN="local", GOPROXY="off")

    def go(*a):  # vet also looks at the packages below, such as upstream/
        return subprocess.run([*(["taskset", "-c", b["cores"]] if b["cores"] else []), b["go"], *a, *(["-tags", b["tags"]] if b["tags"] else []), b["package"] + "/..." * (a[0] == "vet")],
                              cwd="src", env=e, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)

    with Slot("build", 3), cf.ThreadPoolExecutor(2) as ex:
        vet = ex.submit(go, "vet") if b["vet"] else None
        p = go("test", "-c", "-trimpath", "-ldflags=-w", "-o", here + "/t.test")
        v = vet.result() if vet else p
    if os.path.isdir(f"src/{b['package']}/testdata"):
        os.symlink(os.path.normpath(f"src/{b['package']}/testdata"), "testdata")
    if p.returncode or v.returncode:
        return "\n".join(dict.fromkeys((v.stdout + p.stdout).splitlines())) or "go test -c failed"
    return ""


def find_functions():
    """{name: [address, size, file offset]} of the assembly functions of the package"""
    want, found = job["symbols"], {}
    for l in subprocess.run(["nm", "-S", "t.test"], capture_output=True, text=True).stdout.splitlines():
        p = l.split()
        if len(p) == 4 and p[2] in "Tt":
            base = p[3][:-5] if p[3].endswith(".abi0") else p[3]
            if base in want and (base != p[3] or want[base] not in found):
                found[want[base]] = (int(p[0], 16), int(p[1], 16))
    data = open("t.test", "rb").read()
    phoff, phn = struct.unpack_from("<Q", data, 32)[0], struct.unpack_from("<H", data, 56)[0]
    seg = [struct.unpack_from("<IIQQQQQQ", data, phoff + 56 * i) for i in range(phn)]
    return {name: [addr, size, next(o + addr - va for ty, _, o, va, _, fs, _, _ in seg if ty == 1 and va <= addr < va + fs)]
            for name, (addr, size) in sorted(found.items())}


def cover():
    """Which basic blocks of the original amd64 assembly do the recording tests execute? Each block in
    turn starts with INT3; if the tests still pass, it was not executed."""
    j, funcs = job["cover"], {}
    for l in subprocess.run(["nm", "-S", "t.test"], capture_output=True, text=True).stdout.splitlines():
        p = l.split()
        if len(p) == 4 and p[2] in "Tt" and (p[3].startswith(job["module"] + "/pkg") and p[3].endswith(".abi0") or p[3] in j["static"]):
            funcs[p[3].split("/")[-1].split(".", 1)[-1].replace(".abi0", "")] = (int(p[0], 16), int(p[1], 16))
    data = open("t.test", "rb").read()
    phoff, phn = struct.unpack_from("<Q", data, 32)[0], struct.unpack_from("<H", data, 56)[0]
    seg = [struct.unpack_from("<IIQQQQQQ", data, phoff + 56 * i) for i in range(phn)]
    blocks, dead = [], []
    for name, (addr, size) in sorted(funcs.items()):
        text = subprocess.run(["objdump", "-d", "--no-show-raw-insn", f"--start-address={addr}", f"--stop-address={addr + size}", "t.test"], capture_output=True, text=True).stdout
        code = {int(m[1], 16) - addr: re.sub(r"\s+", " ", m[2]).strip() for m in re.finditer(r"^\s*([0-9a-f]+):\t(.*)$", text, re.M)}
        at, start, entered = sorted(code), {0}, {0}
        for a, b in zip(at, at[1:] + [size]):
            if re.match(r"(j|loop|ret|xbegin)", code[a]):
                start.add(b)
                m = re.match(r"\S+ (?:\S+ )*?([0-9a-f]+) <", code[a])
                if m:
                    start.add(int(m[1], 16) - addr)
                    entered.add(int(m[1], 16) - addr)
                if not re.match(r"(jmp|ret)", code[a]):
                    entered.add(b)
        if not any("*" in t for t in code.values() if t.startswith("jmp")):
            dead += [f"{name}+{k:#x}" for k in sorted(start - entered) if k in code and not re.match(r"(int3|nop|xchg %ax,%ax|cs nop|data16)", code[k])]
            start &= entered  # nothing jumps or falls to the other blocks
        start = sorted(k for k in start if k in code)
        for a, b in zip(start, start[1:] + [size]):
            body = [code[k] for k in at if a <= k < b and not re.match(r"(int3|nop|xchg %ax,%ax|cs nop|data16)", code[k])]
            if body and "morestack" not in " ".join(body):
                off = next(o + addr + a - va for ty, _, o, va, _, fs, _, _ in seg if ty == 1 and va <= addr + a < va + fs)
                first = re.sub(r"[0-9a-f]+ <[^>+]*(\+0x[0-9a-f]+)?>", lambda t: t[1] or "+0x0", body[0])
                blocks.append([off, f"{name}+{a:#x}", len(body), first])
    tmp = f"/dev/shm/claude-port-{os.getpid()}"
    os.makedirs(tmp)

    def worker(k):
        p, res = f"{tmp}/{k}.test", []
        with open(p, "wb") as f:
            f.write(data)
        os.chmod(p, 0o755)
        os.makedirs(f"{tmp}/{k}")
        if run([p, "-test.run", "^Test", "-test.count=1", f"-golden.write={tmp}/{k}"], 70)[0]:
            return [["the tests fail without a change", 0, ""]]
        for b in blocks[k::j["workers"]]:
            for byte in (0xCC, None):
                with open(p, "r+b") as f:
                    f.seek(b[0])
                    f.write(bytes([data[b[0]] if byte is None else byte]))
                if byte:
                    code, _ = run([p, "-test.run", "^Test", "-test.count=1", "-test.timeout=60s", f"-golden.write={tmp}/{k}"], 70)
                    if code == 0:
                        res.append(b[1:])
        return res

    try:
        with Slot("cover", 1), cf.ThreadPoolExecutor(j["workers"]) as ex:
            t = time.time()
            missed = [x for r in ex.map(worker, range(j["workers"])) for x in r]
            return {"functions": sorted(funcs), "blocks": len(blocks), "missed": sorted(missed), "dead": dead, "seconds": round(time.time() - t, 1)}
    finally:
        shutil.rmtree(tmp, ignore_errors=True)


def source_lines(keys):
    """mutant -> 'file.s:12 '"""
    if not keys:
        return {}
    at = [f"{functions[k.split('|')[0]][0] + int(k.split('|')[1], 16):#x}" for k in keys]
    text = subprocess.run([job["build"]["go"], "tool", "addr2line", "t.test"], input="\n".join(at) + "\n", capture_output=True, text=True,
                          env=dict(env, HOME=job["work"] + "/home", GOCACHE=job["work"] + "/home/gocache", GOTOOLCHAIN="local")).stdout.splitlines()[1::2]
    return {k: l.split("/")[-1] + " " if ".s:" in l else "" for k, l in zip(keys, text + [""] * len(keys))}


def uses_sve(dis):
    return any(re.search(r"\bz\d+\b", t) for d in dis.values() for t in d.values())


def test():
    args = ["./t.test", "-test.run", job.get("run", "^Test"), "-test.v", "-test.count=1", f"-test.timeout={job['timeout']}s"]
    if job.get("write"):
        args.append("-golden.write=.")
    with Slot("test", job["test_slots"]):
        t = time.time()
        code, text = run(args, job["timeout"] + 10)
        r = {"code": code, "seconds": round(time.time() - t, 3)}
        if code == 0 and uses_sve(out.get("disassembly", {})):
            c, t16 = run(args, job["timeout"] + 10, short_vectors)
            r["vl16"] = "" if c == 0 else t16[:1500] or "failed"
    r["text"] = text if len(text) < 9000 else text[:5000] + "\n...\n" + text[-3500:]
    r["notes"] = [l.strip() for l in text.splitlines() if "PATH " in l or "GOLDEN " in l]
    if job.get("write"):
        r["golden"] = {f: open(f).read() for f in os.listdir(".") if f.endswith(".golden")}
    return r


def soak():
    """Run the tests with other random seeds; return a digest per seed and golden file."""
    j, res = job["soak"], {}
    deadline = None

    def one(seed):
        if time.time() > deadline:
            return
        d = f"soak{seed}"
        os.makedirs(d)
        code, text = run(["./t.test", "-test.run", "^Test", "-test.count=1", "-test.timeout=120s", f"-golden.seed={seed}", f"-golden.write={d}"], 130)
        files = {f: [l for l in open(f"{d}/{f}").read().splitlines() if l[:1] != "#"] for f in sorted(os.listdir(d))}
        shutil.rmtree(d)
        res[seed] = {"code": code, "text": text[-1500:] if code else "", "files": files if j.get("full") else {f: hashlib.sha256("\n".join(l).encode()).hexdigest()[:16] for f, l in files.items()}}

    with Slot("soak", 1):
        deadline = time.time() + j["seconds"]
        with cf.ThreadPoolExecutor(j["workers"]) as ex:
            list(ex.map(one, j["seeds"]))
    return res


def bench():
    b = job["bench"]
    best, disturbed, names, clocks = {}, {}, {}, []
    with Slot("bench", len(b["cores"])) as i:
        for _ in range(b["count"]):  # whole rounds, so that a short disturbance does not hit all samples of one benchmark
            code, text = run(["taskset", "-c", str(b["cores"][i]), "./t.test", "-test.run", "^$", "-test.bench", b.get("match", "."),
                              f"-test.benchtime={b['time']}", "-test.timeout=600s"], 620, GOMAXPROCS="1")
            for l in text.splitlines():
                p = l.split()
                if len(p) >= 4 and p[0].startswith("Benchmark") and p[3] == "ns/op":
                    name = p[0].split("/", 1)[1] if "/" in p[0] else p[0]
                    ns = float(p[2])
                    names[name] = 1
                    ghz = float(p[-2]) if p[-1] == "GHz" else 2.9
                    if ghz < 2.45:  # another process used this core, so neither clock nor time is right
                        disturbed[name] = min(disturbed.get(name, 1e99), ns)
                        continue
                    clocks.append(ghz)
                    if abs(ghz / 2.9 - 1) > 0.02:  # the host lowers the clock for a while
                        ns *= ghz / 2.9
                    best[name] = min(best.get(name, 1e99), ns)
            if code:
                break
    ns = {n: best.get(n, disturbed.get(n)) for n in names}
    return {"code": code, "ns": ns, "clock": [min(clocks), max(clocks)] if clocks else [], "text": "" if code == 0 and names else text[-3000:]}


def disassemble():
    """{function: {offset: text}} for the address ranges in the job"""
    out = {}
    for name, (addr, size, _) in functions.items():
        d = out[name] = {}
        text = subprocess.run(["objdump", "-d", "--no-show-raw-insn", f"--start-address={addr}", f"--stop-address={addr + size}", "t.test"],
                              capture_output=True, text=True).stdout
        for l in text.splitlines():
            m = re.match(r"\s*([0-9a-f]+):\t(.*)", l)
            if m:
                # branch targets relative to the function, so that the text does not change with every build
                t = re.sub(r"\b([0-9a-f]+) (<[^>]*>)", lambda t: f"+{int(t[1], 16) - addr:#x}" if 0 <= int(t[1], 16) - addr < size else t[2], m[2].split("//")[0])
                d[int(m[1], 16) - addr] = re.sub(r"\s+", " ", t).strip()
    return out


def callee_saves(lines):
    """Offsets where clang saves and restores registers for the C calling convention; Go's ABI0 does not need it."""
    seen, saved, out = "", set(), set()
    for k, d in lines.items():
        m = re.match(r"(st|ld)[pr] ((?:[xd]\d+, )+)(\[sp.*)", d)
        if m:
            regs = re.findall(r"\d+", m[2])
            if m[1] == "ld" and (m[2], m[3]) in saved or m[1] == "st" and all((19 <= int(r) <= 26 if m[2][0] == "x" else 8 <= int(r) <= 15)
                                                                              and not re.search(rf"\b[{'xw' if m[2][0] == 'x' else 'bhsdqvz'}]{r}\b", seen) for r in regs):
                saved.add((m[2], m[3]))
                out.add(k)
        seen += d + "\n"
    return out


def mutants(data, dis, n):
    """[file offset, new word, function|offset|kind|instruction]"""
    traps, muts = [], []
    for name, (addr, size, off) in functions.items():
        word = lambda k: struct.unpack_from("<I", data, off + k)[0]
        end, saves = size, callee_saves(dis[name])
        while end >= 4 and word(end - 4) in (0, 0xD503201F):
            end -= 4
        for k in range(0, end, 4):
            w, d = word(k), dis[name].get(k, "?")
            op = d.split(" ")[0]
            if (w in (0, 0xD503201F) or op in ("udf", "?", ".inst") or "morestack" in d or d == "b +0x0"
                    or re.match(r"(ldr x16, \[x28|stur x29, \[sp|sub x29, sp|ldp x29, x30, \[sp, #-)", d)):
                continue

            def add(l, kind, *words):
                l.append([off + k, [v & 0xFFFFFFFF for v in words], f"{name}|{k:#x}|{kind}|{d}"])

            add(traps, "trap", 0xD4200000)
            if k in saves or op == "ret" or op.startswith("prf") or re.search(r"\bsp\b", d) and op in ("add", "sub", "mov"):
                continue
            m = re.match(r"ldu?r[bhsw]*h? ([xwsd])(\d+), \[sp", d)
            if m:  # Go's call wrapper leaves the arguments in registers, so a nop would go unnoticed
                if not re.search(rf"\b[xwsdqvz]{m[2]}\b", " ".join(t for o, t in dis[name].items() if o != k)):
                    continue  # argument that the function does not use
                add(muts, "junk", (0x910003E0 if m[1] in "xw" else 0x2F00E400) | int(m[2]))
                continue
            if re.match(r"ldp [xwsdq]\d+, [xwsdq]\d+, \[sp, #\d+\]$", d):
                add(muts, "next argument", w + (1 << 15))
                continue
            # Without the instruction its register may happen to hold a good value (small arguments, the
            # same value computed before), so a nop that goes unnoticed is followed by a wrong value.
            m = re.match(r"(\w+) [xw](\d+)\b", d)
            wrong = [0x910003E0 | int(m[2])] if m and not re.match(r"(st|cmp|cmn|tst|ccm|cb|tb|b)", op) and int(m[2]) < 31 else []
            add(muts, "nop", 0xD503201F, *wrong)
            if w & 0xFF000010 == 0x54000000:
                add(muts, "invert", w ^ 1)
            elif w & 0x7E000000 in (0x34000000, 0x36000000):
                add(muts, "invert", w ^ 1 << 24)
            elif re.match(r"(cset|csetm|cinc|cinv|cneg) ", d):
                add(muts, "invert", w ^ 1 << 12)
            elif w & 0x7C000000 != 0x14000000 and not re.match(r"(movi|fmov) .*#0x0$|(movi|fmov) .*#0\.0+$", d):
                # move aliases of ORR: the source is the other operand, or both
                field = 1 << 16 if re.match(r"(mov|neg|negs|mvn) [xw]\d+, [xw]\d+(, |$)", d) else 1 << 16 | 1 << 5 if re.match(r"mov [vz]\d+\.\w+, [vz]\d+\.\w+$", d) else 1 << 5
                # a neighbouring register may hold the same value, so try others before giving up
                add(muts, "rn^1", *[w ^ x * field for x in (1, 3, 5, 8, 31)])
    pick = lambda l: l if len(l) <= n else [l[i * len(l) // n] for i in range(n)]
    return pick(traps) + pick(muts), len(traps), len(muts)


def mutate():
    tmp = f"/dev/shm/claude-port-{os.getpid()}"
    os.makedirs(tmp)
    data = open("t.test", "rb").read()
    dis = disassemble()
    args = ["-test.run", job.get("run", "^Test"), "-test.short", "-test.count=1", "-test.timeout=60s"]
    try:
        with Slot("mut", job["mut_slots"]):
            t = time.time()
            deadline = t + job["mutation_seconds"]
            code, text = run(["./t.test", *args], 60)
            base = time.time() - t
            if code != 0:
                return {"error": "unpatched binary fails: " + text[-1500:]}
            limit = max(1.0, base * 25)  # a mutant that loops forever counts as detected
            n = job["limit"] or max(360, int(40 * job["workers"] / (2.5 * (base + 0.006))))
            muts, all_traps, all_muts = mutants(data, dis, n)
            # what survives with 256-bit SVE vectors may matter with 128-bit ones
            short = uses_sve(dis) and run(["./t.test", *args], 60, short_vectors)[0] == 0

            def worker(k):
                p, res = f"{tmp}/{k}.test", []
                with open(p, "wb") as f:
                    f.write(data)
                os.chmod(p, 0o755)
                for m in muts[k::job["workers"]]:
                    if time.time() > deadline:
                        break
                    for word in m[1]:
                        with open(p, "r+b") as f:
                            f.seek(m[0])
                            f.write(struct.pack("<I", word))
                        code, _ = run([p, *args], limit)
                        if code == 0 and short:
                            code, _ = run([p, *args], limit, short_vectors)
                        if code != 0:
                            break
                    res.append([m[2], "pass" if code == 0 else "hang" if code == -9 else "fail"])
                    with open(p, "r+b") as f:
                        f.seek(m[0])
                        f.write(data[m[0]:m[0] + 4])
                return res

            with cf.ThreadPoolExecutor(job["workers"]) as ex:
                res = [x for r in ex.map(worker, range(job["workers"])) for x in r]
            lines = source_lines([k for k, v in res if v == "pass"])
            return {"results": res, "lines": lines, "planned": len(muts), "traps": all_traps, "mutants": all_muts, "base_seconds": round(base, 3), "seconds": round(time.time() - t, 1)}
    finally:
        shutil.rmtree(tmp, ignore_errors=True)


out = {"build": "", "functions": {}}
functions = {}
try:
    out["build"] = build()
    if out["build"]:
        for k in ("disassemble", "test", "cover", "mutate", "soak", "bench"):
            job.pop(k, None)
    elif job["symbols"]:
        functions = out["functions"] = find_functions()
    if job.get("disassemble"):
        out["disassembly"] = disassemble()
    if job.get("test"):
        out["test"] = test()
    if job.get("cover"):
        out["cover"] = cover()
    if job.get("mutate"):
        out["mutation"] = mutate()
    if job.get("soak"):
        out["soak"] = soak()
    if job.get("bench") and out.get("test", {}).get("code", 0) == 0:
        out["bench"] = bench()
finally:
    os.chdir("/")
    shutil.rmtree(here, ignore_errors=True)
json.dump(out, sys.stdout)
