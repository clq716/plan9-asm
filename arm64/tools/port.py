#!/usr/bin/env python3
"""Create, verify and measure the arm64 ports in this directory.

  port.py show  upstream/amd64/<dir> what has to be ported: assembly, declarations, classification, siblings
  port.py new   upstream/amd64/<dir> create the port directory with declarations and test skeletons
  port.py clone <port> <port> [a=b]  copy a finished port to a sibling directory, renaming identifiers
  port.py gen   <port>               regenerate the .s files listed under "gen" in port.json
  port.py dis   <port>               disassembly of the port
  port.py cover [<port> ...]         blocks of the original amd64 assembly that the tests do not execute
  port.py check <port> ...           record on amd64, replay on arm64, mutate, lint, benchmark
  port.py bench [<port> ...]         benchmarks only
  port.py soak  [<port> ...]         repeat the tests with other random inputs on both machines and compare
  port.py status                     one line per state, with the open directories

Machines are read from the JSON file named by PORT_HOSTS:
  {"key": "~/.ssh/id", "work": "/root/x", "x86": "user@host", "arm": "user@host", "mut": "user@host",
   "go": {"x86": "/path/to/go", "arm": "go", "mut": "go"}}
The tests are compiled and run there (Go 1.24 or later); "arm" also runs the benchmarks, "mut" the mutants.
"arm" and "mut" may be the same machine: then cores 4-7 are kept for the benchmarks and everything else runs on cores 0-3.
Working files go to PORT_STATE (default: tools/.state).
"""
import argparse
import concurrent.futures as cf
import hashlib
import io
import json
import os
import re
import shutil
import subprocess
import sys
import tarfile
import threading
import time
from pathlib import Path

TOOLS = Path(__file__).resolve().parent
ROOT = TOOLS.parent
REPO = ROOT.parent
UPSTREAM = REPO / "upstream"
STATE = Path(os.environ.get("PORT_STATE") or TOOLS / ".state")
MODULE = "plan9asm/arm64"


def sh(cmd, **kw):
    return subprocess.run(cmd, capture_output=True, text=True, **kw)


def die(msg):
    sys.exit("port.py: " + msg)


# ---------------------------------------------------------------- corpus

_index = None


def index():
    """test directory -> its amd64 implementations"""
    global _index
    if _index is None:
        _index = {}
        for v in json.load(open(UPSTREAM / "index.json"))["variants"]:
            if v["category"] == "amd64":
                _index.setdefault(v["test_path"], []).append(v)
    return _index


def port_dir(test_path):
    """Name of the port directory; leading underscores would hide it from the go tool."""
    parts = [p for p in test_path.split("/")[1:] if p != "isolated"]
    out = "/".join(p.lstrip("_") for p in parts)
    if out != "/".join(parts) and (UPSTREAM / "amd64" / out).exists():
        out = "/".join("x" + p if p.startswith("_") else p for p in parts)
    # The go command refuses two import paths in one build that differ only in case.
    return {"lfence": "lfence/linux_atmanos"}.get(out, out)


def amd64_dir(port):
    for t in index():
        if port_dir(t) == port:
            return t
    die(f"{port}: no such port directory in the index")


def norm(arg):
    """Accept an upstream path, a port path, or a name relative to either tree."""
    a = os.path.normpath(arg)
    if a.startswith("../"):
        a = str(Path(a).resolve())
    for base in (str(REPO) + "/", "upstream/", "arm64/"):
        a = a.removeprefix(base)
    if a.startswith("_"):
        a = "amd64/" + a  # port_dir strips leading underscores.
    original = a.startswith("amd64/")
    paths = index() if original else {port_dir(t) for t in index()}
    if a not in paths:
        matches = sorted(t for t in paths if t.startswith(a + "/"))
        if len(matches) != 1:
            die(f"{arg}: " + ("choose one of " + " ".join(matches) if matches else "not in the index"))
        a = matches[0]
    return port_dir(a) if original else a


def classification():
    out = {}
    inv = os.environ.get("PORT_INV")
    for f in sorted(Path(inv).glob("*.json")) if inv else []:
        for r in json.load(open(f)):
            out[r["id"]] = r
    return out


def cat(p, limit=100000):
    lines = Path(p).read_text(errors="replace").splitlines()
    print(f"----- {Path(p).relative_to(REPO) if str(p).startswith(str(REPO)) else p} ({len(lines)} lines)")
    print("\n".join(lines[:limit]))
    if len(lines) > limit:
        print(f"... {len(lines) - limit} more lines")


def cmd_show(a):
    cls = classification()
    for arg in a.dirs:
        port = norm(arg)
        t = amd64_dir(port)
        vs = index()[t]
        print(f"=== upstream/{t} -> arm64/{port}" + (" (exists)" if (ROOT / port / "port.json").exists() else ""))
        for v in vs:
            r = cls.get(v["variant"], {})
            print(f"* {v['variant']} {v['function']} isa={v['isa'] or '-'} tag={v['tag'] or '-'} instructions={v['amd64_instructions']} projects={','.join(v['projects'])[:150]}")
            for k in ("core", "abi_group", "portability", "why_not_port", "route", "equality", "difficulty", "semantics", "quirks", "reuse", "go_reference", "test_gap", "notes"):
                if r.get(k):
                    print(f"    {k}: {r[k]}")
        core = {cls[v["variant"]]["core"] for v in vs if v["variant"] in cls}
        sib = sorted({(port_dir(x["test_path"]), cls[x["variant"]]["abi_group"]) for xs in index().values() for x in xs
                      if x["variant"] in cls and cls[x["variant"]]["core"] in core and x["test_path"] != t})
        if sib:
            print("same core elsewhere: " + "; ".join(f"{p} [{g}]{' DONE' if (STATE / 'results' / (slug(p) + '.json')).exists() else ''}" for p, g in sib[:25]))
        d = UPSTREAM / t
        files = sorted(p for p in d.rglob("*") if p.is_file())
        print("files: " + " ".join(str(p.relative_to(d)) for p in files))
        if a.brief:
            continue
        for p in files:
            if p.suffix == ".go" and not p.name.endswith("_test.go") and p.name not in ("features.go", "case.go", "fixture_amd64.go"):
                cat(p, 160)
        for v in vs:
            for g in [d / v["files"]["amd64"]["file"], UPSTREAM / v["path"] / v["files"]["amd64"]["file"]]:
                if g.exists():
                    cat(g, a.lines)
                    break


# ---------------------------------------------------------------- scaffolding

def go_package(t):
    for p in sorted((UPSTREAM / t).glob("*.go")):
        m = re.search(r"^package (\w+)", p.read_text(errors="replace"), re.M)
        if m and not m[1].endswith("_test"):
            return m[1]
    return index()[t][0]["go_package"]


def declarations(files):
    if not files:
        return []
    exe = STATE / "decls"
    if not exe.exists() or exe.stat().st_mtime < (TOOLS / "decls/main.go").stat().st_mtime:
        STATE.mkdir(parents=True, exist_ok=True)
        tmp = STATE / f"decls.{os.getpid()}"
        p = sh(["go", "build", "-o", str(tmp), "./tools/decls"], cwd=ROOT)
        if p.returncode:
            die(p.stderr)
        tmp.replace(exe)
    return json.loads(sh([str(exe), *map(str, files)]).stdout)


ISA = re.compile(r"_?(AVX512\w*|AVX2|AVX|SSSE3|SSE4_?1|SSE4_?2|SSE4|SSE3|SSE2|SSE|ADX|BMI2|SHANI|AESNI|Amd64|AMD64|X86|avx512\w*|avx2|avx|ssse3|sse4|sse2|sse|adx|bmi2|amd64|x86)(?![a-z])")
ROUTES = {"neon": ("neon", "", "NEON"), "neon_or_sve": ("sve", "sve", "SVE"), "sve": ("sve", "sve", "SVE"), "mixed": ("neon+sve", "sve", "SVE"),
          "none": ("neon", "", "NEON"), "crypto_ext": ("crypto", "aes pmull sha1 sha2 sha3 sha512", ""), "scalar": ("scalar", "", ""), "go_is_enough": ("scalar", "", "")}


def cmd_new(a):
    cls = classification()
    for arg in a.dirs:
        port = norm(arg)
        t = amd64_dir(port)
        d = ROOT / port
        if (d / "port.json").exists():
            print(f"arm64/{port} already exists")
            continue
        pkg, vs = go_package(t), index()[t]
        rs = [cls[v["variant"]] for v in vs if v["variant"] in cls]
        x86only = [v["function"] for v in vs if cls.get(v["variant"], {}).get("portability") == "x86_only"]
        if x86only:
            die(f"{t}: classified as x86 only: {', '.join(x86only)}")
        d.mkdir(parents=True, exist_ok=True)
        name, need, suffix = ROUTES.get(rs[0]["route"] if rs else "", ("scalar", "", ""))
        meta = {"amd64": [v["variant"] for v in vs], "core": rs[0]["core"] if rs else "", "route": "", "source": "",
                "equality": rs[0]["equality"] if rs else "", "semantics": rs[0]["semantics"] if rs else "", "notes": "", "survivors": {}, "gen": []}
        (d / "port.json").write_text(json.dumps(meta, ensure_ascii=False, indent=1) + "\n")

        # Declarations: the original package without its tests, and what only its tests declare.
        go_files = sorted((UPSTREAM / t).glob("*.go"))
        decls = [x for x in declarations(go_files) if Path(x["File"]).name not in ("features.go", "fixture_amd64.go")]
        main = [x for x in decls if not x["File"].endswith("_test.go")]
        tests = [x for x in decls if x["File"].endswith("_test.go")]
        asm = "".join(p.read_text(errors="replace") for p in (UPSTREAM / t).rglob("*") if p.suffix in (".s", ".h"))
        fns = [v["function"] for v in vs]
        sigs = {n: x for x in main if x["Kind"] == "asm" for n in x["Names"]}
        used = set(re.findall(r"·(\w+)", asm)) | {u for x in main if x["Names"] and x["Names"][0] in fns for u in x["Uses"]}

        def closure(pool, names):
            out, todo = [], set(names)
            while todo:
                hit = [x for x in pool if x not in out and x["Kind"] in ("const", "type", "var", "func") and todo & set(x["Names"])]
                out += hit
                todo = {u for x in hit for u in x["Uses"]} if hit else set()
            return [x["Text"] for x in pool if x in out]

        main_names = {n for x in main for n in x["Names"]}
        for_x86 = closure(tests, used - main_names)
        sig = sigs[fns[0]]["Text"] if fns[0] in sigs else "func " + fns[0] + re.sub(r" unsafe=unsafe$", "", vs[0]["signature"])[4:]
        for_arm = closure([x for x in decls if x["Kind"] in ("const", "type")], set(re.findall(r"\w+", sig)))
        fn = ISA.sub(suffix, fns[0], count=1) if ISA.search(fns[0]) else fns[0]
        fn = fn if re.match(r"[A-Za-z_]\w*$", fn) else fns[0]
        imp = lambda *texts: 'import "unsafe"\n\n' if any("unsafe." in x for x in texts) else ""
        body = "\n\n".join(for_arm)
        (d / "decl_arm64.go").write_text(f"package {pkg}\n\n{imp(sig, body)}{body}\n\n// {fn} ...: valid lengths, overlap, special values.\n" + ("" if re.search(r"\).*(\[\]|\*|string|unsafe\.Pointer)[^()]*\)?$", sig) else "//\n//go:noescape\n")
                                         + re.sub(r"^func \w+", "func " + fn, sig) + "\n")
        body = "".join("\n\n" + x for x in for_x86)
        golden = '"plan9asm/arm64/internal/golden"'
        (d / "impl_amd64_test.go").write_text(f"package {pkg}\n\n{imp(body)}import {golden}" + ("\n\n// Declared in the original's test files." if for_x86 else "") + body
                                              + "\n\nvar impls = []golden.Impl[portFn]{\n"
                                              + "".join(f"\t{{Name: \"{(v['isa'] or 'amd64').lower()}\", Fn: {v['function']}}},\n" for v in vs) + "}\n")
        (d / "impl_arm64_test.go").write_text(f"package {pkg}\n\nimport {golden}\n\nvar impls = []golden.Impl[portFn]{{\n\t{{Name: \"{name}\""
                                              + (f', Need: "{need}"' if need else "") + f", Fn: {fn}}},\n}}\n")
        typ = re.sub(r"^func \w+", "func", sig)
        lens = "[]" in typ or "string" in typ or re.search(r"\b(n|len|length|size|count) (int|uint)", typ)
        loop = 'for _, n := range golden.Lens(130, 255, 256, 257, 1000, 4096) {\n\t\t\tc := rec.Case(im.Name, fmt.Sprint("n", n))' if lens else \
               'for i := 0; i < 400; i++ {\n\t\t\tc := rec.Case(im.Name, fmt.Sprint("i", i/10))'
        bench = ('for _, n := range []int{8, 64, 1024, 65536} {\n\t\tlabel, bytes := fmt.Sprint("n=", n), n' if lens else '{\n\t\tlabel, bytes := "call", 0')
        (d / "port_test.go").write_text(f"""package {pkg}

import (
	"fmt"
	"testing"
	{'"unsafe"' if "unsafe." in typ else ""}

	{golden}
)

type portFn = {typ}

func TestPort(t *testing.T) {{
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {{
		rng := golden.NewRand(1)
		_ = rng
		{loop}
			c.Out()
		}}
	}})
}}

func BenchmarkPort(b *testing.B) {{
	{bench}
		golden.Bench(b, impls, label, bytes, func(fn portFn, N int) {{
			for i := 0; i < N; i++ {{
			}}
		}})
		golden.Ref(b, "go", label, bytes, func(N int) {{
			for i := 0; i < N; i++ {{
			}}
		}})
	}}
}}
""")
        r = sh(["gofmt", "-w", str(d)])
        print(f"created arm64/{port}: " + " ".join(sorted(p.name for p in d.iterdir())))
        if r.returncode:
            print("  gofmt: " + r.stderr.replace(str(d) + "/", "").strip()[:600])
        if for_x86:
            print("  copied into impl_amd64_test.go because only the original's tests declare them: " + ", ".join(n for x in tests for n in x["Names"] if x["Text"] in for_x86))
        flags = sorted(n for n in used if re.search(r"(?i)has|support|use|enable", n) and (n in main_names or any(n in x["Names"] for x in tests)) and n not in fns)
        if flags:
            print("  dispatch switches read by the assembly, set them in Enable: " + ", ".join(flags))


def cmd_clone(a):
    src, dst = norm(a.src), norm(a.dst)
    s, d = ROOT / src, ROOT / dst
    if not (s / "port.json").exists():
        die(f"arm64/{src} does not exist")
    if (d / "port.json").exists():
        if any(d.glob("*.s")) or any(d.glob("testdata/*.golden")):
            die(f"arm64/{dst} already exists")
        shutil.rmtree(d)  # only the skeleton written by "new"
    t = amd64_dir(dst)
    ren = [("package " + go_package(amd64_dir(src)), "package " + go_package(t)), (f'"{MODULE}/{src}/', f'"{MODULE}/{dst}/')] + [tuple(x.split("=", 1)) for x in a.rename]
    d.mkdir(parents=True, exist_ok=True)
    for p in s.rglob("*"):
        if not p.is_file() or "testdata" in p.parts:
            continue
        name = str(p.relative_to(s))
        for x, y in ren[2:] if a.all else []:
            name = name.replace(x, y)
        q = d / name
        q.parent.mkdir(parents=True, exist_ok=True)
        text = p.read_text()
        for x, y in ren:
            if a.all:
                text = text.replace(x, y)
            text = re.sub(r"(?<![A-Za-z0-9_])" + re.escape(x) + r"(?![A-Za-z0-9_])", y, text) if re.match(r"^\w", x) else text.replace(x, y)
        q.write_text(text)
    meta = json.loads((d / "port.json").read_text())
    meta["amd64"] = [v["variant"] for v in index()[t]]
    meta["cloned_from"] = src
    (d / "port.json").write_text(json.dumps(meta, ensure_ascii=False, indent=1) + "\n")
    print(f"cloned arm64/{src} -> arm64/{dst}; now adapt impl_amd64_test.go and run check")


def cmd_gen(a):
    for arg in a.dirs:
        generate(norm(arg), a.extra)


def generate(port, extra):
    tool = os.environ.get("C2PLAN9") or die("C2PLAN9 must name c2plan9.py")
    if True:
        d = ROOT / port
        meta = json.loads((d / "port.json").read_text())
        if not meta.get("gen"):
            die(f'{port}: port.json has no "gen" entries, e.g. {{"c":"csrc/x.c","func":"x_neon","sig":"func X(dst, a []byte) int","march":"armv8.2-a+sve","out":"X_arm64.s"}}')
        outs = {}
        for g in meta["gen"]:
            if g.get("cmd"):
                p = sh(g["cmd"], cwd=d)
                if p.returncode:
                    print((p.stdout + p.stderr)[-3500:])
                    die(f"{port}: {' '.join(g['cmd'])} failed")
                if p.stdout:
                    (d / g["out"]).write_text(p.stdout)
                sh(["gofmt", "-w", str(d / g["out"])]) if g["out"].endswith(".go") else None
                print(f"{port}/{g['out']}: written by {' '.join(g['cmd'])}")
                continue
            outs.setdefault(g.get("out") or re.search(r"func (\w+)", g["sig"])[1] + "_arm64.s", []).append(g)
        for out, gs in outs.items():
            vs = []
            for g in gs:
                v = {"input": str(d / g["c"]), "c_func": g["func"], "go_sig": g["sig"], "march": g.get("march", "armv8.2-a+sve"), "opt_level": g.get("opt", "O3")}
                if g.get("cflags"):
                    v["cflags"] = g["cflags"]
                if g.get("slice_mode"):
                    v["slice_mode"] = g["slice_mode"]
                vs.append(v)
            work = STATE / "gen" / slug(port)
            work.mkdir(parents=True, exist_ok=True)
            m = work / (out + ".json")
            m.write_text(json.dumps({"output_s": str(d / out), "output_go": str(work / "decl.go"), "package": "p", "build_tags": "arm64", "variants": vs}))
            cmd = [sys.executable, tool, "--batch", str(m), "--go", shutil.which("go")] + extra
            p = sh(cmd, env=dict(os.environ, C2PLAN9_NO_DEFAULT_INCLUDES="1"))
            text = (p.stdout + p.stderr).strip()
            if p.returncode:
                print(text[-3500:])
                die(f"{port}/{out}: generation failed")
            text_s = re.sub(r"\A(//.*\n)+", lambda m: "// Code generated by c2plan9.py from " + ", ".join(dict.fromkeys(g["c"] for g in gs))
                            + "; DO NOT EDIT.\n" + "".join(l + "\n" for l in m[0].splitlines() if "build" in l), (d / out).read_text(), count=1)
            (d / out).write_text(text_s)
            keep = [l.strip() for l in text.splitlines() if re.search(r"warn|警告|spill|SPILL|BLOAT|stack|栈", l, re.I) and not re.match(r'\s*"(code|\w+)": ("?[A-Z_]+"?|0|\[\]?),?$', l)]
            n = sum(1 for l in (d / out).read_text().splitlines() if re.match(r"\s+[A-Z]", l) and "PCALIGN" not in l)
            print(f"{port}/{out}: {n} instructions" + ("\n" + "\n".join(keep[:12]) if keep else ""))


def refresh(port):
    """Run the generators if their input is newer than their output."""
    d = ROOT / port
    gens = json.loads((d / "port.json").read_text()).get("gen", [])
    outs = [d / (g.get("out") or re.search(r"func (\w+)", g["sig"])[1] + "_arm64.s") for g in gens]
    cs = [p for p in (d / "csrc").glob("*") if p.suffix in (".c", ".h", ".py", ".go")]
    # port.json also holds the notes, so only the gen entries themselves count
    stamp = STATE / "gen" / (slug(port) + ".gen")
    now = json.dumps(gens, sort_keys=True)
    old = stamp.read_text() if stamp.exists() else None
    if not outs or all(o.exists() for o in outs) and (old in (now, None)) and min(o.stat().st_mtime for o in outs) >= max([p.stat().st_mtime for p in cs], default=0):
        if outs and old is None:
            stamp.parent.mkdir(parents=True, exist_ok=True)
            stamp.write_text(now)
        return False
    generate(port, [])
    for o in outs:
        os.utime(o)
    stamp.parent.mkdir(parents=True, exist_ok=True)
    stamp.write_text(now)
    return True


# ---------------------------------------------------------------- checking

def slug(port):
    return port.replace("/", "__")


def hosts():
    f = os.environ.get("PORT_HOSTS")
    if not f:
        die("PORT_HOSTS is not set")
    return json.load(open(f))


def port_files(port):
    """Everything needed to compile the tests of a port: {name on the machine: local file or its content}"""
    out, todo = {"src/go.mod": ROOT / "go.mod"}, [port]
    for p in todo:  # grows by the imported packages of this module
        for f in sorted([*(ROOT / p).glob("*.*"), *(ROOT / p / "testdata").glob("*")]):
            if f.suffix in (".go", ".s", ".h") or f.parent.name == "testdata":
                out[f"src/{f.relative_to(ROOT)}"] = f
            if f.suffix == ".go":
                todo += [i for i in dict.fromkeys(re.findall(rf'"{MODULE}/([^"\s]+)"', f.read_text())) if i not in todo]
    return out


def amd64_files(port):
    """The original package without its own tests, plus the port's test files; the package path and its build tags"""
    t = amd64_dir(port)
    group = "/".join(t.split("/")[:2])
    d = "src/pkg" + t[len(group):]
    out = port_files("internal/golden")
    # the whole group becomes part of this module, so imports of packages in the original modules change their names
    modules = {re.search(r"^module\s+(\S+)", m.read_text(), re.M)[1]: "/".join([MODULE, "pkg", *m.parent.relative_to(UPSTREAM / group).parts]) for m in (UPSTREAM / group).rglob("go.mod")}
    for f in (UPSTREAM / group).rglob("*"):
        rel = f.relative_to(UPSTREAM / group)
        if f.is_file() and f.name not in ("go.mod", "README.md") and "testdata" not in rel.parts and not (f.parent == UPSTREAM / t and f.name.endswith("_test.go")):
            out[f"src/pkg/{rel}"] = f
            if f.suffix == ".go" and any(f'"{m}/' in f.read_text() for m in modules):
                text = f.read_text()
                for m, new in modules.items():
                    text = text.replace(f'"{m}/', f'"{new}/')
                out[f"src/pkg/{rel}"] = text.encode()
    for f in (ROOT / port).glob("*_test.go"):
        out[f"{d}/{f.name}"] = f
    for f in (ROOT / port / "testdata").glob("*"):  # fixtures for //go:embed
        if f.suffix != ".golden":
            out[f"{d}/testdata/{f.name}"] = f
    return out, d[4:], " ".join(sorted({v["tag"] for v in index()[t]} - {""}))


def symbols(port):
    """Assembly functions of the port as they are named in the binary: {symbol: short name}"""
    out = {}
    for p in (ROOT / port).glob("*.s"):
        for m in re.finditer(r"^TEXT\s+([^\s(<]*)(<>)?[^(]*\(SB\)", p.read_text(), re.M):
            n = m[1].split("·")[-1]
            out[n if m[2] else f"{MODULE}/{port}.{n}"] = n
    return out


def shared():
    """Do the mutants run on the machine that also runs the benchmarks?"""
    h = hosts()
    return h["mut"] == h["arm"]


def remote(host, port, job, timeout=3600):
    """Compile the tests of a port on a machine, run the job there (remote.py) and return its JSON result."""
    h = hosts()
    if host == "x86":
        files, package, tags = amd64_files(port)
    else:
        files, package, tags = port_files(port), port, ""
    name = f"{h['work']}/jobs/{os.getpid()}-{time.time_ns()}"
    job = dict(job, work=h["work"], build={"go": h.get("go", {}).get(host, "go"), "package": "./" + package, "tags": tags, "arch": "amd64" if host == "x86" else "arm64",
                                           "cores": "0,1" if host == "arm" and not shared() else "", "vet": job.get("vet")}, symbols={} if host == "x86" else symbols(port))
    if host != "x86" and shared():
        job.setdefault("affinity", [0, 1, 2, 3])
    buf = io.BytesIO()
    with tarfile.open(fileobj=buf, mode="w:gz", compresslevel=1) as tar:
        for dst, src in {**files, "job.json": json.dumps(job).encode(), "remote.py": TOOLS / "remote.py"}.items():
            data = src if isinstance(src, bytes) else src.read_bytes()
            i = tarfile.TarInfo(dst)
            i.size = len(data)
            tar.addfile(i, io.BytesIO(data))
    ctl = os.environ.get("XDG_RUNTIME_DIR", "")
    mux = ["-o", "ControlMaster=auto", "-o", f"ControlPath={ctl}/port-%C", "-o", "ControlPersist=300"] if ctl else []
    cmd = ["ssh", "-i", os.path.expanduser(h["key"]), "-o", "BatchMode=yes", "-o", "LogLevel=ERROR", "-o", "ConnectTimeout=15", *mux, h[host],
           f"mkdir -p {name} && cd {name} && tar xzmf - && ulimit -c 0 && exec python3 remote.py"]
    note = threading.Timer(40, lambda: print(f"... still waiting for the {host} machine", file=sys.stderr, flush=True))
    note.daemon = True
    note.start()
    for attempt in range(4):
        p = subprocess.run(cmd, input=buf.getvalue(), capture_output=True, timeout=timeout)
        if p.returncode != 255:  # 255: the connection itself failed
            break
        time.sleep(1 + 2 * attempt)
    note.cancel()
    try:
        out = json.loads(p.stdout)
    except ValueError:
        die(f"{host} job failed ({p.returncode}): {p.stderr.decode()[-1500:]} {p.stdout.decode()[-500:]}")
    if out["build"]:
        out["build"] = out["build"].replace(package + "/", "").strip()[-4000:]
    return out


def digest(paths):
    h = hashlib.sha256()
    for p in sorted(paths):
        h.update(p.name.encode() + b"\0" + p.read_bytes() + b"\0")
    return h.hexdigest()[:16]


def sources(port):
    return [p for p in (ROOT / port).rglob("*") if p.is_file() and p.suffix in (".s", ".go", ".h", ".c") and "testdata" not in p.parts]


# Optional CPU features, named as in /proc/cpuinfo, and the instructions that need them.
FEATURES = {
    "sve": r"\b[zp]\d+\b|^(rdvl|addvl|cnt[bhwd]|inc[bhwd]|dec[bhwd]) ", "aes": r"^aes", "pmull": r"^pmull2? v\d+\.1q", "sha1": r"^sha1", "sha2": r"^sha256",
    "sha512": r"^sha512", "sha3": r"^(eor3|rax1|xar|bcax) ", "sm3": r"^sm3", "sm4": r"^sm4", "crc32": r"^crc32", "atomics": r"^(ldadd|ldset|ldclr|ldeor|swp|cas)",
    "asimdrdm": r"^sqrdml[as]h ", "asimddp": r"^[us]dot v", "i8mm": r"^(usdot|sudot|usmmla|ummla|smmla) v", "asimdhp": r"^f(?!cvtn)\w+ v\d+\.[48]h",
    "fcma": r"^(fcmla|fcadd) v", "asimdfhm": r"^fml[as]l2? v", "jscvt": r"^fjcvtzs ", "flagm": r"^(cfinv|rmif|setf8|setf16)\b", "svei8mm": r"^(usdot|sudot|usmmla|ummla|smmla) z"}


def lint(dis, source):
    bad = []
    for name, lines in dis.items():
        for a, d in lines.items():
            op = d.split(" ")[0]
            if op in ("nop", "udf") or d.startswith("."):
                continue
            where = f"{name}+{int(a):#x}: {d}"
            if re.search(r"\b[wx]18\b", d):
                bad.append("uses R18 (platform register): " + where)
            if re.search(r"\b[wx]28\b", d) and not re.match(r"ldr x16, \[x28(, #0x10)?\]|ldr x16, \[x28, #16\]", d):
                bad.append("touches R28 (g): " + where)
            if op in ("bl", "blr", "br", "svc", "brk") and "morestack" not in d:
                bad.append("call or trap, explain it in notes: " + where)
            if re.search(r"\bx29\b", d) and not re.match(r"(stur x29, \[sp, #-(0x)?8\]|sub x29, sp, #(0x)?8|ldp x29, x30, \[sp, #-(0x)?8\]|ldur x29, \[sp, #-(0x)?8\]|stp x29, x30, \[|add x29, sp, (#|x27$))", d):
                bad.append("touches R29 (frame pointer): " + where)
            if re.search(r"\b[wx]27\b", d) and re.search(r"\bR27\b|\b[wx]27\b", source):
                bad.append("uses R27 (assembler temporary), check it is not clobbered: " + where)
    seen = {}
    for b in bad:
        seen.setdefault(b.split(":")[0], []).append(b)
    return [x for v in seen.values() for x in v[:3]] + [f"... {len(v) - 3} more: {k}" for k, v in seen.items() if len(v) > 3]


def test_digest(port):
    return digest(list((ROOT / port).glob("*_test.go")) + list((ROOT / "internal/golden").glob("*.go")))


def cover(port, again=False):
    """Run the tests on amd64 once per basic block of the original assembly, with a trap in that block."""
    f, tests = STATE / "cover" / (slug(port) + ".json"), test_digest(port)
    if f.exists() and not again:
        c = json.load(open(f))
        if c.get("tests") == tests:
            return c
    static = set()  # functions declared with <>
    for p in (UPSTREAM / "/".join(amd64_dir(port).split("/")[:2])).rglob("*.[sh]"):
        static |= {m.split("·")[-1] for m in re.findall(r"^TEXT\s+([^\s(<]*)<>", p.read_text(errors="replace"), re.M)}
    out = remote("x86", port, {"cover": {"static": sorted(static), "workers": 3}})
    if out["build"]:
        die(out["build"])
    c = dict(out["cover"], port=port, tests=tests)
    f.parent.mkdir(parents=True, exist_ok=True)
    f.write_text(json.dumps(c, indent=1))
    return c


FAST = "--fast: mutation and benchmark not run"


def check(port, a):
    t0 = time.time()
    d = ROOT / port
    meta = json.loads((d / "port.json").read_text())
    res = {"port": port, "amd64": amd64_dir(port), "sources": digest(sources(port)), "time": time.strftime("%F %T")}
    say, problems = [], []

    if refresh(port):
        res["sources"] = digest(sources(port))

    fmt = sh(["gofmt", "-l", str(d)]).stdout.split()
    if fmt:
        subprocess.run(["gofmt", "-w", str(d)])
        res["sources"] = digest(sources(port))
    tests = test_digest(port)
    cached = STATE / "x86" / (slug(port) + ".json")
    old = json.load(open(cached)) if cached.exists() else {}
    use_old = old.get("tests") == tests and not a.x86 and (d / "testdata").exists()
    if use_old:
        res["x86"] = old["x86"]
    else:
        job = {"test": True, "write": True, "timeout": 240, "test_slots": 3, "bench": {"cores": [3], "time": a.time, "count": 3}}
        out = remote("x86", port, job)
        if out["build"]:
            return res, [out["build"]], ["the tests do not compile together with the original amd64 package"]
        if out["test"]["code"]:
            return res, [out["test"]["text"]], ["the tests fail on the original amd64 assembly"]
        (d / "testdata").mkdir(exist_ok=True)
        for p in (d / "testdata").glob("*.golden"):
            p.unlink()
        for f, text in out["test"]["golden"].items():
            (d / "testdata" / f).write_text(text)
        res["x86"] = {"notes": out["test"]["notes"], "seconds": out["test"]["seconds"], "ns": out.get("bench", {}).get("ns", {}), "bench_error": out.get("bench", {}).get("text", "")}
        cached.parent.mkdir(parents=True, exist_ok=True)
        cached.write_text(json.dumps({"tests": tests, "x86": res["x86"]}))
    if not list((d / "testdata").glob("*.golden")):
        problems.append("no golden file was recorded")
    for n in res["x86"]["notes"]:
        if "skipped" in n:
            problems.append("amd64 path not verified: " + n)
    say.append("amd64: " + " | ".join(re.sub(r"^\S+: ", "", n) for n in res["x86"]["notes"] if "GOLDEN" in n or "skipped" in n) + f" | {res['x86']['seconds']} s")

    job = {"vet": True, "disassemble": True, "test": True, "timeout": 240, "test_slots": 6}
    if not a.fast:
        job["bench"] = {"cores": [4, 5, 6, 7] if shared() else [2, 3, 4, 5, 6, 7], "time": a.time, "count": 4}
    with cf.ThreadPoolExecutor(3) as ex:
        main = ex.submit(remote, "arm", port, job)
        blocks = None if a.fast else ex.submit(cover, port, a.x86)
        mut = None if a.fast else ex.submit(remote, "mut", port, {"mutate": True, "limit": a.mutants, "workers": 4 if shared() else 3, "mut_slots": 1 if shared() else 3, "mutation_seconds": a.seconds})
        out = main.result()
        if out["build"]:
            return res, [out["build"]], ["arm64 build or vet failed"]
        missing = set(symbols(port).values()) - set(out["functions"])
        if missing:
            problems.append("TEXT symbols not linked into the test: " + ", ".join(sorted(missing)))
        res["functions"] = {n: {"instructions": f[1] // 4} for n, f in out["functions"].items()}
        if out["test"]["code"]:
            return res, say + [out["test"]["text"]], problems + ["the test fails on arm64"]
        res["lint"] = lint(out["disassembly"], "".join(p.read_text() for p in d.glob("*.s")))
        for m in re.finditer(r"^//go:noescape\nfunc (\w+)\(.*\) (\(?.*(\[\]|\*|string|unsafe\.Pointer).*)$", "".join(p.read_text() + "\n" for p in d.glob("*.go") if not p.name.endswith("_test.go")), re.M):
            res["lint"].append(f"{m[1]} returns a pointer, so //go:noescape is wrong if it can point into an argument: remove it or explain it in notes")
        excused = meta.get("lint_ok") or {}  # {"part of the message": "reason"}
        unused = [k for k in excused if not any(k in l for l in res["lint"])]
        if unused:
            problems.append("port.json \"lint_ok\" excuses messages that do not appear: " + "; ".join(unused))
        for l in res["lint"]:
            if any(k in l for k in excused):
                say.append("lint, explained in port.json: " + l)
                continue
            say.append("lint: " + l)
            if not l.startswith(("call or trap", "... ")) and "noescape" not in l or not meta.get("notes"):
                problems.append("lint")
        text = [t for l in out["disassembly"].values() for t in l.values()]
        cpu = [f for f, r in FEATURES.items() if any(re.search(r, t) for t in text)]
        meta = json.loads((d / "port.json").read_text())
        if meta.get("cpu") != cpu:
            meta = {k: v for k, v in meta.items() if k != "cpu"}
            i = list(meta).index("route") + 1 if "route" in meta else 0
            meta = dict([*list(meta.items())[:i], ("cpu", cpu), *list(meta.items())[i:]])
            (d / "port.json").write_text(json.dumps(meta, ensure_ascii=False, indent=1))
        impl = (d / "impl_arm64_test.go").read_text()
        lack = [f for f in cpu if not re.search(rf"\b{f}\b", impl)]
        if lack:
            problems.append("impl_arm64_test.go: Need lacks " + " ".join(lack))
        res["arm"] = {"notes": out["test"]["notes"], "seconds": out["test"]["seconds"]}
        for n in res["arm"]["notes"]:
            if "skipped" in n:
                problems.append("arm64 path not verified: " + n)
        if not any("GOLDEN" in n for n in res["arm"]["notes"]):
            problems.append("no recorded result was compared on arm64")
        say.append("arm64: " + " | ".join(re.sub(r"^\S+: ", "", n) for n in res["arm"]["notes"] if "GOLDEN" in n or "skipped" in n) + f" | {res['arm']['seconds']} s")
        if a.fast:
            return res, say, problems + [FAST]
        m = mut.result()["mutation"]
        c = blocks.result()
    why = meta.get("amd64_not_executed") or {}
    res["cover"] = {"blocks": c["blocks"], "missed": [x[0] for x in c["missed"]]}
    absent = sorted({v["function"] for v in index()[amd64_dir(port)] if v["variant"] in meta["amd64"]} - set(c["functions"]))
    if absent:
        problems.append("the amd64 tests never call " + ", ".join(absent))
    open_ = [x for x in c["missed"] if x[0] not in why]
    say.append(f"original code executed by the tests on amd64: {c['blocks'] - len(c['missed'])} of {c['blocks']} blocks")
    say += [f"  not executed: {at} ({n} instructions): {first}" for at, n, first in open_[:25]]
    if open_:
        problems.append(f"{len(open_)} blocks of the original amd64 code are never executed: add inputs that reach them, or explain in port.json, e.g. \"amd64_not_executed\": {{\"{open_[0][0]}\": \"reason\"}}")
    stale = sorted(set(why) - set(res["cover"]["missed"]))
    if stale:
        problems.append("port.json \"amd64_not_executed\" names blocks that are executed: " + ", ".join(stale))
    res["ns"], res["clock"] = out["bench"]["ns"], out["bench"]["clock"]
    res["vl16"] = out["test"].get("vl16")  # None: no SVE, "": passes with 128-bit vectors as well
    if res["vl16"] and "256 位" not in meta.get("notes", ""):
        problems.append("the test fails with 128-bit SVE vectors (other arm64 servers): make the code independent of the vector length, or write 只适用于 256 位 SVE in notes and say so in the doc comment")
    if out["bench"]["text"]:
        problems.append("benchmark failed: " + out["bench"]["text"][-800:])

    if "error" in m:
        problems.append(m["error"])
    else:
        got = {k: v for k, v in m["results"]}
        never = [k for k, v in got.items() if "|trap|" in k and v == "pass"]
        dead = {k.rsplit("|", 2)[0] for k in never}
        traps = sum("|trap|" in k for k in got)
        rest = {k: v for k, v in got.items() if "|trap|" not in k}
        alive = [k for k, v in rest.items() if v == "pass" and k.rsplit("|", 2)[0] not in dead]
        # Skipping a branch whose inversion is noticed only takes the slower of two
        # equivalent paths; so does the comparison in front of it.
        jump = re.compile(r"(b|b\.\w+|cbn?z|tbn?z) ")
        control = {k for k in alive if "|nop|" in k and jump.match(k.rsplit("|", 1)[1]) and rest.get(k.replace("|nop|", "|invert|")) != "pass"}
        for k in alive:
            name, off, kind, text = k.split("|", 3)
            if re.match(r"(cmp|cmn|tst|ccmp|subs|ptest|whilelo|whilelt) ", text):
                near = {int(c.split("|")[1], 16) for c in control if c.startswith(name + "|")}
                if any(int(off, 16) < o <= int(off, 16) + 16 for o in near):
                    control.add(k)
        alive = [k for k in alive if k not in control]
        for k in control:
            del rest[k]
        found = sum(v != "pass" for v in rest.values())
        res["mutation"] = {"traps": traps, "never_executed": never, "mutants": len(rest), "generated": m["mutants"], "detected": found, "survivors": alive, "control_flow": sorted(control),
                           "base_seconds": m["base_seconds"], "cut_short": len(got) < m["planned"]}
        share = found / len(rest) if rest else 1
        if out["test"].get("vl16"):
            say.append("with 128-bit SVE vectors: " + "\n  ".join(out["test"]["vl16"].strip().splitlines()[:6]))
        say.append(f"mutation: {traps}/{m['traps']} instructions trapped, {len(never)} never executed; {found}/{len(rest)} mutants detected ({share:.0%}), {len(control)} skipped branches without effect, "
                   f"test takes {m['base_seconds']} s, {m['seconds']} s total" + (" CUT SHORT, make the short test faster" if res["mutation"]["cut_short"] else "")
                   + (f"; only a sample of {m['mutants']} mutants, use --mutants 100000 for all" if m["planned"] < m["traps"] + m["mutants"] else ""))
        line = m["lines"]
        for k in never[:25]:
            say.append("  never executed: " + line[k] + k.replace("|trap|", " "))
        for k in sorted(k for k in control if "|nop|b " in k)[:a.survivors]:
            say.append("  skipping this unconditional branch changes nothing, see that the code behind it computes the same: " + line[k] + k.replace("|nop|", " "))
        for k in alive[:a.survivors]:
            say.append("  survived: " + line[k] + k.replace("|", " ") + ("   (the constant ^1, ^3, ^5, ^8 and ^31: no test notices any of them)" if re.search(r"\|rn\^1\|mov[zkn]? \w+, #", k) else ""))
        if len(alive) > a.survivors:
            say.append(f"  ... {len(alive) - a.survivors} more survivors")
        why = meta.get("survivors") or {}
        if not isinstance(why, dict):
            problems.append('port.json "survivors" must be {"instruction text": "reason"}')
        else:
            shown = {k: "{0} {2} {3}".format(*k.split("|", 3)) for k in never + alive}
            open_ = [k for k in shown if not any(w in shown[k] for w in why)]
            stale = [w for w in why if not any(w in t for t in shown.values())]
            if m["planned"] != m["traps"] + m["mutants"] or len(got) != m["planned"]:
                stale = []  # not all mutants were tried
            if stale and a.prune:
                meta["survivors"] = {k: v for k, v in why.items() if k not in stale}
                (d / "port.json").write_text(json.dumps(meta, ensure_ascii=False, indent=1))
                say.append("removed explanations that no longer apply: " + "; ".join(stale))
            elif stale:
                problems.append("port.json \"survivors\" explains mutants that no longer survive: " + "; ".join(stale))
        if open_:
            problems.append(f"{len(open_)} survivors or never executed instructions are not explained: extend the tests, or add {{\"instruction text\": \"reason\"}} to port.json \"survivors\"")

    say += table(res)
    if res["x86"].get("bench_error"):
        problems.append("the benchmark stopped on x86, are its inputs valid for the original? " + res["x86"]["bench_error"].strip()[:500])
    for k in ("route", "source"):
        if not meta.get(k):
            problems.append(f'port.json "{k}" is empty')
    if len({n.split("/")[0] for n in res["ns"] if n.startswith("asm:") and not n.startswith(("asm:other", "asm:upstream"))}) > 1 and not meta.get("notes"):
        problems.append("several arm64 implementations: keep the fastest, or explain in notes why both stay")
    res["seconds"] = round(time.time() - t0, 1)
    return res, say, problems


def ours(res):
    """Names of the implementations that belong to the port; the others are only there to compare with."""
    return {n for line in res.get("arm", {}).get("notes", []) for g in re.findall(r"impls=(\S+)", line) for n in g.split(",")}


def table(res):
    ns, x, own = res["ns"], res["x86"]["ns"], ours(res)
    who, labels = [], []
    for n in ns:
        w, l = n.split("/", 1) if "/" in n else (n, "")
        who += [w] if w not in who else []
        labels += [l] if l not in labels else []
    if not labels:
        return ["no benchmark results"]
    c = res.get("clock")
    out = [f"clock {c[0]:.2f}-{c[1]:.2f} GHz during the benchmarks, times are scaled to 2.9 GHz"] if c and c[0] < 2.84 else []
    out += ["ns/op on 920B" + " " * 9 + "".join(f"{w[:16]:>17}" for w in who) + "   best asm vs go   original on x86"]
    for l in labels:
        asm = [ns[f"{w}/{l}"] for w in who if w.startswith("asm:") and w != "asm:other" and (not own or w[4:] in own) and f"{w}/{l}" in ns]
        g = ns.get(f"go/{l}")
        o = [v for n, v in x.items() if n.startswith("asm:") and n.split("/", 1)[-1] == l]
        out.append(f"{l[:21]:<22}" + "".join(f"{ns[f'{w}/{l}']:>17.5g}" if f"{w}/{l}" in ns else " " * 17 for w in who) + (f"{g / min(asm):>15.2f}x" if g and asm else " " * 16) + (f"{min(o):>18.5g}" if o else ""))
    return out


def cmd_bench(a):
    cores = [int(x) for x in (a.cores or ("2,3" if a.host == "x86" else "4,5,6,7" if shared() else "2,3,4,5,6,7")).split(",")]
    # Benchmark names are BenchmarkPort/<impl>/<label>. A label may have several levels itself; a pattern without a slash may match any of them.
    pattern = "././" + a.label if a.label == "." or "/" in a.label else "|".join(f"{'./' * k}({a.label})" for k in (2, 3, 4))
    for d in a.dirs or sorted(str(p.parent.relative_to(ROOT)) for p in ROOT.rglob("port.json")):
        port = norm(d)
        if a.host != "x86":
            refresh(port)
        out = remote(a.host, port, {"bench": {"cores": cores, "time": a.time, "count": a.count, "match": pattern}})
        if out["build"]:
            die(out["build"])
        out = out["bench"]
        cached, last = STATE / "x86" / (slug(port) + ".json"), STATE / "results" / (slug(port) + ".json")
        arm = json.load(open(last)).get("arm", {}) if last.exists() else {}
        x86 = json.load(open(cached))["x86"] if cached.exists() and a.host != "x86" else {"ns": {}}
        print("=== arm64/" + port, *table(dict(out, x86=x86, arm=arm)), out["text"], sep="\n", flush=True)
        if a.save:
            (STATE / "bench").mkdir(exist_ok=True)
            (STATE / "bench" / (slug(port) + (".x86" if a.host == "x86" else "") + ".json")).write_text(
                json.dumps({"port": port, "sources": digest(sources(port)), "ns": out["ns"], "clock": out["clock"], "error": out["text"], "time": time.strftime("%F %T")}, indent=1))


def soak(port, seeds, seconds, full=False):
    refresh(port)
    job = {"seeds": seeds, "seconds": seconds, "full": full}
    with cf.ThreadPoolExecutor(2) as ex:
        out = [ex.submit(remote, host, port, {"soak": dict(job, workers=w)}) for host, w in (("x86", 3), ("mut", 4))]
        out = [o.result() for o in out]
    if out[0]["build"] or out[1]["build"]:
        die(out[0]["build"] or out[1]["build"])
    return out[0]["soak"], out[1]["soak"]


def cmd_soak(a):
    """Repeat the tests with other random inputs on both machines and compare the recordings."""
    bad = 0
    for d in a.dirs or sorted(str(p.parent.relative_to(ROOT)) for p in ROOT.rglob("port.json")):
        port = norm(d)
        x86, arm = soak(port, list(range(a.first, a.first + a.seeds)), a.seconds)
        both = sorted(set(x86) & set(arm), key=int)
        diff = [k for k in both if x86[k]["code"] or arm[k]["code"] or x86[k]["files"] != arm[k]["files"]]
        print(f"=== arm64/{port}: {len(both) - len(diff)} of {len(both)} seeds agree" + ("" if len(both) == a.seeds else f" ({a.seeds} requested, time limit)"))
        for k in diff[:3]:
            for who, r in (("amd64", x86[k]), ("arm64", arm[k])):
                if r["code"]:
                    print(f"  seed {k}: the test fails on {who}\n    " + "\n    ".join(r["text"].strip().splitlines()[:12]))
        k = next((k for k in diff if not x86[k]["code"] and not arm[k]["code"]), None)
        if k:
            fx, fa = (r[k]["files"] for r in soak(port, [int(k)], a.seconds, True))
            for f in fx:
                l = [(p, q) for p, q in zip(fx[f], fa.get(f, [])) if p != q]
                print(f"  seed {k}, {f}: {len(l)} groups differ" + "".join(f"\n    amd64 {p}\n    arm64 {q}" for p, q in l[:4]))
        bad += bool(diff) or not both
        (STATE / "soak").mkdir(exist_ok=True)
        (STATE / "soak" / (slug(port) + ".json")).write_text(json.dumps({"port": port, "sources": digest(sources(port)), "first": a.first, "seeds": len(both), "different": diff, "time": time.strftime("%F %T")}))
        sys.stdout.flush()
    sys.exit(1 if bad else 0)


def cmd_cover(a):
    """Blocks of the original amd64 assembly that the tests do not execute."""
    for arg in a.dirs or sorted(str(p.parent.relative_to(ROOT)) for p in ROOT.rglob("port.json")):
        port = norm(arg)
        c = cover(port, True)
        print(f"=== arm64/{port}: {c['blocks'] - len(c['missed'])} of {c['blocks']} blocks executed in {len(c['functions'])} functions, {len(c['dead'])} without an entry, {c['seconds']} s")
        for at, n, first in c["missed"]:
            print(f"  {at} ({n} instructions): {first}")
        sys.stdout.flush()


def cmd_dis(a):
    for arg in a.dirs:
        port = norm(arg)
        out = remote("arm", port, {"disassemble": True})
        if out["build"]:
            die(out["build"])
        out = out["disassembly"]
        for name, lines in out.items():
            print(f"=== {name}")
            for off, text in lines.items():
                print(f"{int(off):6x}  {text}")


def cmd_check(a):
    bad = 0
    for arg in a.dirs:
        port = norm(arg)
        res, say, problems = check(port, a)
        problems = list(dict.fromkeys(problems))
        res["problems"] = problems
        f = STATE / "results" / (slug(port) + ".json")
        f.parent.mkdir(parents=True, exist_ok=True)
        fast = problems == [FAST]
        old = json.load(open(f)) if fast and f.exists() else {}
        if not fast or old.get("sources") != res["sources"] or old.get("problems", 1):  # keep a complete result of the same sources
            f.write_text(json.dumps(res, ensure_ascii=False, indent=1))
        print(f"=== arm64/{port}")
        print("\n".join(say))
        print("RESULT: " + ("PASS" if not problems else "fast checks passed, mutation and benchmark not run" if fast else "NEEDS WORK\n  - " + "\n  - ".join(problems)))
        bad += bool(problems) and not fast
    sys.exit(1 if bad else 0)


def cmd_status(a):
    done, stale, fail, started = [], [], [], []
    ports = {port_dir(t) for t in index()}
    for p in sorted(ports):
        f = STATE / "results" / (slug(p) + ".json")
        if not (ROOT / p / "port.json").exists():
            continue
        if not f.exists():
            started.append(p)
            continue
        r = json.load(open(f))
        if r.get("problems"):
            fail.append(p)
        elif r["sources"] != digest(sources(p)):
            stale.append(p)
        else:
            done.append(p)
    print(f"{len(ports)} directories: {len(done)} pass, {len(stale)} changed since their last check, {len(fail)} with problems, {len(started)} never checked, {len(ports) - len(done) - len(stale) - len(fail) - len(started)} not started")
    for n, l in (("changed", stale), ("problems", fail), ("unchecked", started)):
        if l:
            print(f"{n}: " + " ".join(l))


ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
sub = ap.add_subparsers(dest="cmd", required=True)
p = sub.add_parser("show")
p.add_argument("dirs", nargs="+")
p.add_argument("--lines", type=int, default=400, help="assembly lines to print")
p.add_argument("--brief", action="store_true", help="classification only")
p = sub.add_parser("new")
p.add_argument("dirs", nargs="+")
p = sub.add_parser("clone")
p.add_argument("src")
p.add_argument("dst")
p.add_argument("rename", nargs="*", help="Old=New, whole identifiers")
p.add_argument("--all", action="store_true", help="rename inside longer identifiers and in file names as well")
p = sub.add_parser("gen")
p.add_argument("dirs", nargs="+")
p.add_argument("--extra", action="append", default=[], help="extra c2plan9.py option, e.g. --extra=--no-vectorize")
p = sub.add_parser("soak")
p.add_argument("dirs", nargs="*", help="default: all, one after another")
p.add_argument("--seeds", type=int, default=40)
p.add_argument("--first", type=int, default=1)
p.add_argument("--seconds", type=int, default=60, help="time limit per machine")
p = sub.add_parser("cover")
p.add_argument("dirs", nargs="*", help="default: all, one after another")
p = sub.add_parser("dis")
p.add_argument("dirs", nargs="+")
p = sub.add_parser("check")
p.add_argument("dirs", nargs="+")
p.add_argument("--fast", action="store_true", help="only build, record and replay")
p.add_argument("--x86", action="store_true", help="record again even if the tests did not change")
p.add_argument("--time", default="20ms", help="benchtime")
p.add_argument("--mutants", type=int, default=0, help="limit; default: as many as fit in about 40 s, at least 360")
p.add_argument("--seconds", type=int, default=90, help="mutation time limit")
p.add_argument("--survivors", type=int, default=30, help="survivors to print")
p.add_argument("--prune", action="store_true", help="remove explanations of mutants that no longer survive from port.json")
p = sub.add_parser("bench")
p.add_argument("dirs", nargs="*", help="default: all, one after another")
p.add_argument("--cores", default="", help="one free core of these is used")
p.add_argument("--host", default="arm", choices=("arm", "mut", "x86"))
p.add_argument("--save", action="store_true", help="keep the numbers in the state folder")
p.add_argument("--time", default="30ms", help="benchtime")
p.add_argument("--count", type=int, default=5, help="rounds; the smallest value counts")
p.add_argument("--label", default=".", help="regexp for the benchmark labels, e.g. 'n=(8|64)$'; with a slash one regexp per level, e.g. 'dict=16$/n=8$'")
sub.add_parser("status")


def main():
    a = ap.parse_args()
    globals()["cmd_" + a.cmd](a)


if __name__ == "__main__":
    main()
