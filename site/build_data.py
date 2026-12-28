#!/usr/bin/env python3
"""Build static JSON datasets for the plan9-asm showcase website.

Reads directly from the verified plan9-asm repository (general + crypto corpora)
to produce layered, fast-loading JSON files under site/data/.
"""

import argparse
import csv
import json
import re
import statistics
from collections import Counter, defaultdict
from pathlib import Path


REPO_ROOT = Path(__file__).resolve().parents[1]
SITE_DIR = Path(__file__).resolve().parent

# Plan 9 AMD64 ISA mnemonic detectors (handles Plan 9 Q/L/W/B suffixes & register forms)
AMD64_ISA_RULES = [
    (
        "AVX-512",
        re.compile(
            r"\b(V[A-Z0-9]*Z\b|VMOVDQU(64|32|16|8)\b|VMOVDQA(64|32)\b|KMOV[BWDQ]\b|KORTEST|KAND|KOR[BWDQ]|KNOT|VPTERNLOG|VPERMT2|VPERMI2|VCOMPRESS|VEXPAND|VPGATHER|VPSCATTER|VPCMP[BQWD]\b|VPMADD52|VPDPBUSD|VPOPCNT|Z[0-9]{1,2}\b|K[1-7]\b)"
        ),
    ),
    (
        "VNNI / GFNI",
        re.compile(r"\b(VPDPBUSD|VPDPWSSD|VGF2P8|GF2P8)\b"),
    ),
    (
        "AVX / AVX2",
        re.compile(
            r"\b(VP[A-Z0-9]{2,}|VMOV[A-Z0-9]+|VADD[PS][SD]|VSUB[PS][SD]|VMUL[PS][SD]|VDIV[PS][SD]|VPERM[A-Z0-9]+|VSHUF[A-Z0-9]+|VBROADCAST[A-Z0-9]+|VEXTRACT[A-Z0-9]+|VINSERT[A-Z0-9]+|VZEROUPPER|Y[0-9]{1,2}\b)"
        ),
    ),
    (
        "FMA",
        re.compile(r"\bV?FM(ADD|SUB|NADD|NSUB)[0-9]{3}[PS][SD]\b"),
    ),
    (
        "SSE4 / SSSE3",
        re.compile(
            r"\b(PSHUFB|PALIGNR|PMADDUBSW|PMULHRSW|PINSR[BWDQ]|PEXTR[BWDQ]|PTEST|PMOVSX|PMOVZX|PCMPGTQ|PMULLD|PCMPEQQ|ROUND[PS][SD]|BLEND|MPSADBW|PHMINPOSUW|CRC32[BQWL]|POPCNT[QLW])\b"
        ),
    ),
    (
        "SSE / SSE2",
        re.compile(
            r"\b(MOVOU|MOVOA|MOVAPS|MOVUPS|MOVAPD|MOVUPD|MOVDQA|MOVDQU|PXOR|PAND|POR|PADDD|PADDQ|PADDW|PADDB|PSUB[BWDQ]|PMUL[A-Z]+|PSLL|PSRL|PSRA|PCMPEQ|PCMPGT|PMOVMSKB|PUNPCK|PACK[SU]S|PSHUFD|SHUFPS|ADDPS|MULPS|ADDPD|MULPD|ADDSS|ADDSD|MULSS|MULSD|SQRTSD|SQRTSS|UCOMIS[SD]|X[0-9]{1,2}\b)"
        ),
    ),
    (
        "BMI / BMI2 / ADX",
        re.compile(
            r"\b(TZCNT[LQW]?|LZCNT[LQW]?|ANDN[LQ]|BEXTR[LQ]|BLSI[LQ]|BLSMSK[LQ]|BLSR[LQ]|BZHI[LQ]|MULX[LQ]|PDEP[LQ]|PEXT[LQ]|RORX[LQ]|SARX[LQ]|SHLX[LQ]|SHRX[LQ]|ADCX[LQ]|ADOX[LQ])\b"
        ),
    ),
    (
        "AES-NI / PCLMUL / SHA",
        re.compile(
            r"\b(V?AESENC|V?AESENCLAST|V?AESDEC|V?AESDECLAST|V?AESIMC|AESKEYGENASSIST|V?PCLMULQDQ|SHA1[A-Z0-9]*|SHA256[A-Z0-9]*)\b"
        ),
    ),
    (
        "LOCK 原子 / 屏障",
        re.compile(r"\b(LOCK|XCHG[BWLQ]?|CMPXCHG[BWLQ]?|CMPXCHG16B|XADD[BWLQ]?|MFENCE|LFENCE|SFENCE|PAUSE)\b"),
    ),
    (
        "CPUID / 系统指令",
        re.compile(r"\b(CPUID|XGETBV|RDTSC|RDTSCP|SYSCALL|LDMXCSR|STMXCSR|FXSAVE|XRSTOR|FINIT)\b"),
    ),
]

ARM64_CPU_LABELS = {
    "v8.0": "ARMv8.0 基础 / NEON",
    "sve": "SVE (VLA 谓词向量)",
    "atomics": "LSE (atomics 原子)",
    "uscat": "LSE2 (uscat 128位原子)",
    "asimddp": "ASIMDDP (点积 UDOT)",
    "crc32": "CRC32 硬件校验",
    "pmull": "PMULL 有限域乘",
    "aes": "AES 硬件加密",
    "sha1": "SHA-1 硬件扩展",
    "sha2": "SHA-256 硬件扩展",
    "sha3": "SHA-3 (EOR3/BCAX/XAR)",
    "sha512": "SHA-512 硬件扩展",
    "sm3": "国密 SM3 指令",
    "sm4": "国密 SM4 指令",
    "fcma": "FCMA 复数乘加",
    "asimdrdm": "ASIMDRDM 饱和舍入乘加",
    "ecv": "ECV 自同步计数器",
}

EXCLUDED_REASON_LABELS = {
    "pure_jump": "纯跳转包装（无计算逻辑）",
    "java_source": "非 Go 汇编（含 Java/跨语言干扰）",
    "bsd_only": "BSD 平台专属",
    "privileged_kernel_io": "内核特权 I/O 指令",
    "darwin_only": "macOS / Darwin 专属",
    "windows_abi": "Windows ABI 专属",
    "sanitizer_race_runtime": "Race/Sanitizer 运行时桩",
    "special": "特殊占位与样本",
    "diagnostic": "诊断反例",
    "ptrace_signal_destructive_stub": "信号/ptrace 破坏性桩",
    "plan9_only": "Plan 9 OS 专属",
    "unobservable_hint": "不可观测微架构提示",
    "upstream_asm_defect": "上游原版汇编构建/语义缺陷",
    "runtime_abi_obsolete": "废弃 Go Runtime ABI",
    "windows_build_only": "仅限 Windows 构建",
    "incorrect_result": "上游结果错误且无意义",
    "darwin_probe": "Darwin 探测桩",
    "darwin_abi": "Darwin ABI 专属",
}

OP_DOMAIN_LABELS = {
    "numeric-vector": "数值与向量计算",
    "crypto-storage": "密码学、哈希与编码存储",
    "codec-parse": "字节扫描、解析与查找",
    "compression": "压缩与解压核心",
    "codec-transform": "数据变换与位打包",
    "memory": "内存拷贝与清零",
}


def load_json(path: Path):
    return json.loads(path.read_text(encoding="utf-8"))


def load_csv(path: Path):
    with path.open(encoding="utf-8-sig", newline="") as f:
        return list(csv.DictReader(f))


def read_text_capped(path: Path, max_lines: int = 360):
    if not path.is_file():
        return None
    raw = path.read_text(encoding="utf-8", errors="replace")
    lines = raw.splitlines()
    total = len(lines)
    truncated = total > max_lines
    content = "\n".join(lines[:max_lines])
    return {"text": content, "lines": total, "truncated": truncated}


def strip_asm_comments(text: str) -> str:
    text = re.sub(r"//.*", "", text)
    text = re.sub(r"/\*.*?\*/", "", text, flags=re.S)
    return text


def detect_amd64_isas(root: Path, variant: dict, csv_row: dict) -> list[str]:
    info = variant["files"].get("amd64")
    if not info:
        return []
    version_dir = root / variant["path"]
    texts = []
    for key in ("file", "assembly_entry"):
        rel = info.get(key)
        if rel:
            p = version_dir / rel
            if p.is_file():
                texts.append(p.read_text(encoding="utf-8", errors="ignore"))
    for inc in variant.get("go_assembly_includes", []):
        p = version_dir / inc
        if p.is_file() and p.stat().st_size < 512_000:
            texts.append(p.read_text(encoding="utf-8", errors="ignore"))
    combined = strip_asm_comments("\n".join(texts))
    # Remove DATA / GLOBL literal tables to avoid false positives from hex/symbol names
    code_lines = [
        ln for ln in combined.splitlines()
        if not ln.lstrip().startswith(("DATA ", "GLOBL ", "#define", "#include"))
    ]
    code = "\n".join(code_lines)

    tags = []
    for label, rx in AMD64_ISA_RULES:
        if rx.search(code):
            tags.append(label)

    # Also consult dispatch ISA annotation from index.csv if helpful
    disp = csv_row.get("分派依据中的指令集", "")
    if "AVX512" in disp and "AVX-512" not in tags:
        tags.insert(0, "AVX-512")
    if "VNNI" in disp and "VNNI / GFNI" not in tags:
        tags.append("VNNI / GFNI")
    if ("AVX2" in disp or "AVX" in disp) and "AVX / AVX2" not in tags and "AVX-512" not in tags:
        tags.append("AVX / AVX2")
    if ("BMI" in disp or "ADX" in disp) and "BMI / BMI2 / ADX" not in tags:
        tags.append("BMI / BMI2 / ADX")
    if "SHANI" in disp and "AES-NI / PCLMUL / SHA" not in tags:
        tags.append("AES-NI / PCLMUL / SHA")

    if not tags:
        tags.append("通用标量 x86-64")
    return tags


def classify_gen_kind(manifest: dict | None, arm64_dir: Path | None, status: str) -> str:
    if status == "unported":
        return "unported"
    if status == "retained":
        return "retained"
    if not manifest:
        return "hand"
    if status == "ported":
        gen = manifest.get("gen")
        if not gen:
            return "hand"
        if isinstance(gen, dict):
            return "c" if "c" in gen else "cmd"
        if isinstance(gen, list):
            return "c" if any(isinstance(x, dict) and "c" in x for x in gen) else "cmd"
        return "hand"
    # optimized
    if arm64_dir and (arm64_dir / "csrc").is_dir():
        return "cmd"
    return "hand"


def parse_defects_md(path: Path, default_arch: str, corpus_prefix: str = "") -> list[dict]:
    text = path.read_text(encoding="utf-8")
    defects = []
    current_cat = "官方 ARM64 汇编缺陷" if default_arch == "official_arm64" else "未分类"
    # Match H2 or H3 depending on document structure
    lines = text.splitlines()
    blocks = []
    if default_arch == "amd64":
        # H2 is category, H3 is each defect
        cur_block = None
        for ln in lines:
            m2 = re.match(r"^##\s+(.+?)(?:（\d+\s*条）)?\s*$", ln)
            m3 = re.match(r"^###\s+(.+)$", ln)
            if m2:
                if cur_block:
                    blocks.append(cur_block)
                    cur_block = None
                current_cat = m2.group(1).strip()
            elif m3:
                if cur_block:
                    blocks.append(cur_block)
                cur_block = {"category": current_cat, "title": m3.group(1).strip(), "body": []}
            elif cur_block is not None:
                cur_block["body"].append(ln)
        if cur_block:
            blocks.append(cur_block)
    else:
        # H2 is each defect
        cur_block = None
        for ln in lines:
            m2 = re.match(r"^##\s+(.+)$", ln)
            if m2:
                if cur_block:
                    blocks.append(cur_block)
                cur_block = {"category": current_cat, "title": m2.group(1).strip(), "body": []}
            elif cur_block is not None:
                cur_block["body"].append(ln)
        if cur_block:
            blocks.append(cur_block)

    for b in blocks:
        title = b["title"]
        body_lines = b["body"]
        # Extract project from trailing （...）
        proj_m = re.search(r"（([^（）]+)）\s*$", title)
        project = proj_m.group(1).strip() if proj_m else "上游项目"
        summary_lines = []
        evidence = ""
        locations = []
        arm64_fix = ""
        for ln in body_lines:
            s = ln.strip()
            if not s:
                continue
            if s.startswith("- 证据："):
                evidence = s[len("- 证据："):].strip()
            elif s.startswith("- 位置："):
                # parse markdown links [label](path)
                for lm in re.finditer(r"\[([^\]]+)\]\(([^)]+)\)", s):
                    raw_path = lm.group(2).replace("../", corpus_prefix)
                    locations.append({"label": lm.group(1), "path": raw_path})
                if not locations:
                    locations.append({"label": s[len("- 位置："):].strip(), "path": ""})
            elif s.startswith("- arm64 版：") or s.startswith("- 本目录的版本："):
                arm64_fix = re.sub(r"^- (?:arm64 版|本目录的版本)：", "", s).strip()
                arm64_fix = re.sub(r"\[([^\]]+)\]\([^)]+\)", r"\1", arm64_fix)
            elif not s.startswith("- "):
                summary_lines.append(s)

        summary = " ".join(summary_lines)
        # Heuristic for public API reachability
        reachable = any(
            kw in (summary + " " + evidence)
            for kw in ("公开接口", "正常调用能走到", "正常使用可以碰到", "原项目能走到", "会执行到这条路径", "正是这样调用")
        )
        defects.append(
            {
                "arch": default_arch,
                "category": b["category"],
                "title": title,
                "project": project,
                "summary": summary,
                "evidence": evidence,
                "locations": locations[:6],
                "arm64_fix": arm64_fix,
                "reachable": reachable,
            }
        )
    return defects


def parse_integration_md(path: Path) -> list[dict]:
    text = path.read_text(encoding="utf-8")
    lines = text.splitlines()
    projects = []
    # Parse summary table
    table_re = re.compile(r"^\|\s*\[([^\]]+)\]\(#([^)]+)\)\s*\|\s*([0-9a-f]+)\s*\|\s*(\d+)\s*\|\s*(\d+)\s*\|\s*(\d+)\s*\|")
    proj_map = {}
    for ln in lines:
        m = table_re.match(ln)
        if m:
            item = {
                "project": m.group(1),
                "anchor": m.group(2),
                "commit": m.group(3),
                "integrated_dirs": int(m.group(4)),
                "unreachable_dirs": int(m.group(5)),
                "skipped_dirs": int(m.group(6)),
                "summary": "",
                "speed_note": "",
                "cpu_note": "",
            }
            projects.append(item)
            proj_map[item["project"]] = item

    # Parse per-project sections to pull brief verification & speed highlights
    cur = None
    buf = []
    def flush(cur_item, b):
        if not cur_item:
            return
        paras = [x.strip() for x in b if x.strip() and not x.strip().startswith("|")]
        for p in paras:
            clean = re.sub(r"\[([^\]]+)\]\([^)]+\)", r"\1", p)
            if clean.startswith("- **速度**") or clean.startswith("速度：") or "速度" in clean[:12]:
                cur_item["speed_note"] = re.sub(r"^-?\s*\*\*速度\*\*[:：]?\s*", "", clean)[:240]
            elif clean.startswith("- **CPU 特性**") or "CPU 特性" in clean[:14]:
                cur_item["cpu_note"] = re.sub(r"^-?\s*\*\*CPU 特性\*\*[:：]?\s*", "", clean)[:200]
            elif not cur_item["summary"] and not clean.startswith("- "):
                cur_item["summary"] = clean[:260]
        if not cur_item["summary"] and paras:
            cur_item["summary"] = re.sub(r"\[([^\]]+)\]\([^)]+\)", r"\1", paras[0])[:260]

    for ln in lines:
        m2 = re.match(r"^##\s+(.+)$", ln)
        if m2:
            flush(cur, buf)
            title = m2.group(1).strip()
            # strip trailing commit in parens if present
            name = title.split("（")[0].split("(")[0].strip()
            cur = proj_map.get(name)
            buf = []
        elif cur is not None:
            buf.append(ln)
    flush(cur, buf)
    return projects


def official_urls(origins: list[dict]) -> list[str]:
    from urllib.parse import quote
    links = []
    for o in origins:
        if not o.get("has_upstream_arm64"):
            continue
        base = f"https://github.com/{o['project']}/blob/{o['commit']}/"
        entries = o.get("arm64_entries", [])
        if entries:
            links.extend(f"{base}{quote(e['file'])}#L{e['line']}" for e in entries)
        else:
            links.extend(base + quote(p) for p in o.get("arm64_files", []))
    return list(dict.fromkeys(links))


def amd64_urls(origins: list[dict]) -> list[str]:
    from urllib.parse import quote
    links = []
    for o in origins:
        base = f"https://github.com/{o['project']}/blob/{o['commit']}/"
        ent = o.get("amd64_entry")
        if ent and ent.get("file"):
            ln = f"#L{ent['line']}" if ent.get("line") else ""
            links.append(f"{base}{quote(ent['file'])}{ln}")
        else:
            links.extend(base + quote(p) for p in o.get("amd64_files", []))
    return list(dict.fromkeys(links))


def build_skill_data():
    """Build sanitized public Skill precipitation payload (architecture, scale, redlines, tracers)."""
    summary = {
        "kernels_total": 224,
        "kernel_tiers_total": 379,
        "kernel_tiers": {
            "neon": 163,
            "scalar": 148,
            "sve": 59,
            "dotprod": 5,
            "hw_crc32": 2,
            "hw_crc32_3way": 1,
            "hw_sha2": 1,
        },
        "const_parameterized_kernels": 22,
        "shared_headers_total": 26,
        "primitives_total": 11,
        "guidance_topics_total": 9,
        "x86_vector_rows": 181,
        "x86_vector_mnemonics": 378,
        "peephole_rules_total": 62,
        "peephole_patterns_total": 70,
        "abi_patterns_total": 3,
        "signature_views_total": 10,
        "signature_view_groups": {
            "pointer_views": 2,
            "count_views": 5,
            "scalar_views": 1,
            "result_views": 2,
        },
        "test_templates_total": 17,
        "playbooks_total": 9,
        "plan9_docs_total": 26,
        "analysis_forms": 121,
        "analysis_families": 422,
        "analysis_raw_encodings": 53,
        "analysis_mxcsr_ops": 39,
        "deliver_steps": 12,
    }
    kernel_domains = Counter({
        "numeric-vector": 146,
        "crypto-storage": 42,
        "codec-parse": 22,
        "compression": 6,
        "codec-transform": 6,
        "memory": 2,
    })

    skill_payload = {
        "mode": "public",
        "summary": summary,
        "admission_redlines": [
            {"no": "01", "title": "算法自然单元边界", "desc": "只沉淀与具体项目接口、结构体布局解耦的通用算法边界，绝不把单项目整函数汇编直接塞进迁移工具。"},
            {"no": "02", "title": "常数差异参数化", "desc": "仅因多项式、魔数或掩码不同的变体通过常数参数化处理，编译期常量折叠、零分支开销。"},
            {"no": "03", "title": "显著快于整函数直译 C", "desc": "若整函数直译 C + 窥孔规则已能取得同等性能，无需重复入库内核，保持资产集精简高价值。"},
            {"no": "04", "title": "至少两独立项目验证", "desc": "新 C 内核须在至少两个独立开源项目中验证复用价值，从机制上杜绝项目特例污染通用库。"},
            {"no": "05", "title": "目标机对拍 + 严格校验", "desc": "附区分性测试输入，在鲲鹏目标机通过独立 Go 参考对拍与严格注册校验后方可离线合入。"},
        ],
        "forms": [
            {
                "id": "kernels",
                "step": "01",
                "title": "通用多档位 C 内核库 + 签名视图展开",
                "path": "多档位 C 内核 · 声明式签名视图",
                "count_label": f"{summary['kernels_total']} C 内核 · {summary['kernel_tiers_total']} 档位 · {summary['const_parameterized_kernels']} 常数参数化",
                "desc": "移除旧版强耦合单项目整函数汇编库与静态整核识别；改为 224 个跨项目通用 freestanding C 内核（含 59 个 SVE、163 个 NEON、148 个标量等 379 档位），由 10 种声明式签名视图召回并在 920B 保护页子进程实测对拍择优。",
                "breakdown": [{"label": OP_DOMAIN_LABELS.get(k, k), "count": v} for k, v in kernel_domains.most_common()],
            },
            {
                "id": "translator_rules",
                "step": "02",
                "title": "整函数直译 C 向量表 + 数据流窥孔规则",
                "path": "向量指令降级表 · 数据流窥孔规则",
                "count_label": f"{summary['x86_vector_rows']} 向量行 · {summary['peephole_rules_total']} 窥孔规则",
                "desc": "不依赖算法识别，直接将 SSE–AVX2 汇编逐条翻译为等价 C（消融样本直译覆盖率 76.5%）；62 条数据流窥孔规则按「谁的结果喂给谁」逆向改写高代价片段（实测几何均值提速 1.116×，循环改写 1.283×）。",
                "breakdown": [
                    {"label": "SSE–AVX2 向量指令表 (378 助记符)", "count": summary["x86_vector_rows"]},
                    {"label": "数据流窥孔规则", "count": summary["peephole_rules_total"]},
                    {"label": "ABI0 结构模板", "count": summary["abi_patterns_total"]},
                ],
            },
            {
                "id": "playbooks_primitives",
                "step": "03",
                "title": "共享 ACLE 原语头 + 模型手写 C 专题指南",
                "path": "共享 ACLE 原语 · 9 篇算法场景指南",
                "count_label": f"{summary['primitives_total']} 共享头文件 · {summary['playbooks_total']} 篇专题 Playbook",
                "desc": "当入口既未命中 C 内核又被直译器拒译（如仅 AVX-512 或复杂状态机）时，模型不再手写长汇编：先跑参考预检，再按需只读 1 篇算法 Playbook + 11 个共享原语头写出 freestanding C，统一经 Clang + c2plan9 受控编译。",
                "breakdown": [{"label": "共享 ACLE 原语头文件", "count": summary["primitives_total"]}, {"label": "算法场景专题 Playbook", "count": summary["playbooks_total"]}],
            },
            {
                "id": "analysis_assets",
                "step": "04",
                "title": "AMD64 静态指令语义库与 CPG 分析模型",
                "path": "AMD64 静态语义库 · Go AST 提取器",
                "count_label": f"{summary['analysis_families']} 指令族 · {summary['analysis_forms']} 形态 · {summary['analysis_raw_encodings']} 字节编码",
                "desc": "基于真实 go/build 与 Go AST 提取符号、ABI0 帧、常量表、上层调用链和守卫条件；建模 422 个指令族与 39 种 MXCSR 操作，自动完成同族 ISA 档位折叠与硬件探测作用域分类。",
                "breakdown": [
                    {"label": "AMD64 指令族建模", "count": summary["analysis_families"]},
                    {"label": "操作数形态建模", "count": summary["analysis_forms"]},
                    {"label": "原始 BYTE/WORD 编码", "count": summary["analysis_raw_encodings"]},
                    {"label": "MXCSR 浮点控制操作", "count": summary["analysis_mxcsr_ops"]},
                ],
            },
            {
                "id": "runtime_tests",
                "step": "05",
                "title": "运行时特性模板 + 17 套防作弊验证驱动",
                "path": "运行时 HWCAP 模板 · 17 套验证驱动",
                "count_label": f"{summary['test_templates_total']} 套验证模板 · 11 类确定性矩阵 · 6 道防作弊锁",
                "desc": "固化三档差分预言机（纯 Go 对拍 / 基线黄金对拍 / 包测试门禁）、内存保护页、编码还原验证（round-trip）、非法指令命中探针与历史反例永久复验，配合无依赖 HWCAP 模板承接运行时分派。",
                "breakdown": [{"label": "自动化验证与保护页模板", "count": summary["test_templates_total"]}],
            },
            {
                "id": "delivery_engine",
                "step": "06",
                "title": "C 为中间语言的 12 步无人值守单包交付流水线",
                "path": "12 步固定状态机 · Clang + c2plan9",
                "count_label": "12 步固定状态机 · 标准 Clang + c2plan9 受控生成",
                "desc": "串联分析、试跑、起草、接线、就绪检查、编译生成、构建、短输入校准、差分、门禁、检查点与台账登记全链路；严禁人工手改生成的 .s，保障可追溯与可复现。",
                "breakdown": [{"label": "单包交付固定步骤", "count": summary["deliver_steps"]}],
            },
        ],
        "capabilities_before_after": [
            {
                "dimension": "从“堆单项目汇编库”转向“C 为中间语言”",
                "before": "早期版本尝试直接沉淀单项目整函数 ARM64 汇编并靠静态模板识别；跨项目接口或布局一变即 0 命中，无法证明工具具备通用迁移能力。",
                "after": "彻底放弃单项目汇编库与静态整核识别，全部收敛为「通用 C 内核试跑 + 整函数直译 C + Playbook 引导写 C」，统一经标准 Clang + c2plan9 生成合规 Plan 9 汇编。",
                "evidence": "224 个通用 C 内核 (379 档位) + 5 项准入红线，杜绝项目特例",
            },
            {
                "dimension": "算子召回与长尾函数自动覆盖",
                "before": "算子资产太紧则绝大多数真实函数匹配不上，退回给模型手写长汇编；太松则靠模型猜算法极易出错。",
                "after": "内核侧用 10 种签名视图展开 + 22 个常数参数化做松召回，经 920B 保护页子进程对拍严验证；长尾未命中函数由 181 行向量表 + 62 条数据流窥孔直接整函数直译 C。",
                "evidence": "362 入口消融直译覆盖 76.5%；窥孔均值提速 1.116×（协同达 1.414×）",
            },
            {
                "dimension": "降低模型理解门槛与手写返工率",
                "before": "弱模型读 500+ 行汇编易漂移，强模型反复推导耗时耗 Token；手写 C 偶发参考不可用或风格失控。",
                "after": "确定性工具包承担事实提取、直译与编译；仅剩无法自动完成的入口交由模型先跑参考预检，按需只读 1 篇专题 Playbook（9 篇）+ 11 个共享原语头补写 freestanding C。",
                "evidence": "工具为主、模型作胶水，显著压低单函数返工与上下文膨胀",
            },
            {
                "dimension": "源端准入、档位归组与隐蔽调用追踪",
                "before": "SSE/AVX2/AVX-512 同族变体重复迁移；混合文件中的 CPUID 易被整文件误跳或漏掉计算函数；函数变量/薄包装调用难追踪。",
                "after": "基于 Go AST 与类型检查穿透薄包装与守卫条件，同族变体自动折叠只迁主档位（同时允许等价 SSE/AVX2 跨来源竞争择优）；硬件探测仅在核实 ARM64 侧无恒零失效后按源符号豁免。",
                "evidence": "422 指令族 + 121 操作数形态精确建模；RDTSC 与带写探测严禁豁免",
            },
            {
                "dimension": "零模拟器防作弊验收与增量提速",
                "before": "常规 go test 漏检尾部越界、假通过（实际走了 Go 回退）与舍入错误；全仓反复编译测试耗时过长。",
                "after": "17 套验证模板 + 11 类确定性矩阵 + 6 道防自测作弊锁（双种子、历史反例永久复验、非法指令探针验真命中、0 ULP 默认），叠加同包批量差分与增量重链接探针。",
                "evidence": "parquet-go 增量探针省缓存 256.5 MiB；多套回归全量齐平",
            },
            {
                "dimension": "端到端无人值守交付与边界透明",
                "before": "执行期依赖人工中途签收；遇到仅 AVX-512 或密码学安全拦截缺乏清晰处置策略。",
                "after": "预检冻结台账后按 12 步状态机全程无人值守；仅有 AVX-512 的入口转由内核或 Playbook 写 C 交付；密码学语料明确独立隔离，规划走离线通用 C 内核补齐。",
                "evidence": "全链路自动化门禁覆盖，明确区分工具交付与后续攻关边界",
            },
        ],
        "primitives": [],
        "shared_headers": [],
        "playbooks": [],
        "abi_patterns": [],
        "test_templates": [],
        "kernels_by_domain": [
            {"domain": k, "label": OP_DOMAIN_LABELS.get(k, k), "count": v}
            for k, v in kernel_domains.most_common()
        ],
        "kernels": [],
        "peephole_rules": [],
        "tracers": [
            {
                "key": "indexbytetwo",
                "badge": "路径 1 · 通用 C 内核试跑 + 签名视图展开",
                "title": "IndexByteTwo (junegunn/fzf)",
                "variant_id": "v_0f9757632a9f6cc1",
                "steps": [
                    {"stage": "1. 语料抽象与准入", "detail": "从双字节扫描语料中提炼与项目无关的算法边界，满足 ≥2 独立项目与显著快于直译 C 红线，离线合入通用多档 C 内核库（scalar / neon / sve 三档）。"},
                    {"stage": "2. 签名视图松召回", "detail": "迁移新项目时不再靠函数名硬匹配，而是由声明式签名视图展开切片/标量参数自动召回候选，即使参数类型或顺序略有差异也能接入。"},
                    {"stage": "3. 920B 保护页对拍择优", "detail": "在独立子进程紧贴 PROT_NONE 保护页与 Go 参考逐例对拍并计时，SVE 档位胜出（较官方 ARM64 汇编再快 1.81–2.2×）。"},
                    {"stage": "4. 受控编译与自动接线", "detail": "经标准 Clang + c2plan9 生成 NOSPLIT 合规 Plan 9 汇编，自动插入运行时 SVE 特性判断与回退分支，完成 12 步无人值守交付。"},
                ],
            },
            {
                "key": "sum64",
                "badge": "路径 1 · 跨 6 项目归纳通用 C 内核",
                "title": "Sum64 (cespare/xxhash 等 6 项目)",
                "variant_id": "v_f043370235664ee1",
                "steps": [
                    {"stage": "1. 跨项目等价语料汇聚", "detail": "语料库中同一份 xxHash64 核心在 cespare/xxhash、buildkit、buildah 等 6 个独立开源项目中复用，天然满足多项目通用准入红线。"},
                    {"stage": "2. 920B 周期级优化验证", "detail": "通过 MADD 合并乘加把累加器依赖链从官方 6.4 周期压到 4.0 周期，ARMv8.0 零额外特性即比官方 ARM64 快 1.35–1.92×。"},
                    {"stage": "3. 沉淀为通用多档内核", "detail": "抽象为与包解耦的通用 xxHash64 多档 C 内核（scalar / neon 档位），摆脱单一包变量依赖，质数常量内嵌只读段。"},
                    {"stage": "4. 零手写快速迁移", "detail": "后续迁移任意含 xxHash64 汇编的 Go 项目时，经签名视图直接召回对拍、强制内联编译，全流程无需模型手写代码。"},
                ],
            },
            {
                "key": "checksum",
                "badge": "路径 2 · 整函数直译 C + 数据流窥孔（不入特例库）",
                "title": "checksumAVX2 (slackhq/nebula)",
                "variant_id": "v_bee6d00320ba5660",
                "steps": [
                    {"stage": "1. 不把单项目汇编塞入通用库", "detail": "最新迁移架构已淘汰项目专用整函数汇编库——单一来源专用汇编无法证明通用迁移能力，绝不特化入库。"},
                    {"stage": "2. 整函数直译 C + 62 条窥孔", "detail": "对未命中 224 个通用内核的 SSE/AVX2 入口，直接由 181 行向量指令表逐条直译为整函数 C，并运行 62 条数据流窥孔与循环改写（支持 SSE/AVX2 跨来源择优）。"},
                    {"stage": "3. 同台试跑与短输入校准", "detail": "直译 C（开关窥孔两版）在 920B 保护页对拍；针对 40B 短输入 0.88× 拐点（1500B 为 2.90×），必要时自动触发长度阈值校准分流。"},
                    {"stage": "4. 统一 Clang + c2plan9 交付", "detail": "差分通过且不慢于 Go 即经标准 Clang + c2plan9 受控生成 ARM64 汇编，全过程免模型手写、零项目特判。"},
                ],
            },
            {
                "key": "fastgo_avx512",
                "badge": "路径 3 · 仅 AVX-512 拒译 → Playbook 引导写 C",
                "title": "encodeHuffmansArchV4 (intel/fastgo)",
                "variant_id": "v_7107f50206134041",
                "steps": [
                    {"stage": "1. 精准处置仅 AVX-512 入口", "detail": "AVX-512 并非一概忽略——只有同族有 SSE/AVX2 替补时才折叠跳过；仅有 AVX-512 的独立入口仍须迁移，直译器显式拒译 512 位 Z/K 后转路径 3。"},
                    {"stage": "2. 写前参考预检 + 按需读 Playbook", "detail": "先执行参考预检确认基线可用且能检出空实现；模型仅按需读取 1 篇专题指南（位流编码）与 11 个共享原语头，避免冗余上下文干扰。"},
                    {"stage": "3. 模型写 freestanding C 而非汇编", "detail": "模型只产出可读可审的 freestanding C，规避直接手写长段 ARM64 汇编带来的寄存器、栈帧与操作数顺序错误；支持还原验证与位级差分。"},
                    {"stage": "4. 严禁手改 .s，统一编译门禁", "detail": "由 Clang + c2plan9 生成合规汇编并校验 NOSPLIT ≤ 512B；若性能退化，按编译指标反馈改 C 重编而非手改汇编。"},
                ],
            },
            {
                "key": "cpuid",
                "badge": "源端准入 · 硬件探测免生成门禁 + 运行时模板",
                "title": "cpuid / xgetbv 硬件探测族 (52 项)",
                "variant_id": "v_373ec2e4656a0699",
                "steps": [
                    {"stage": "1. 语料边界归纳", "detail": "语料库 52 条 unported 清晰刻画了 x86 架构专有边界（CPUID/XGETBV 23 条、MXCSR/x87 6 条、段寄存器 6 条、multiboot 跳板 5 条等）。"},
                    {"stage": "2. 混合文件按符号严审不整跳", "detail": "静态指令库建模 422 指令族；明确规定 RDTSC 计时器与带内存写入函数绝不可豁免，混合 .s 文件严禁整文件跳过。"},
                    {"stage": "3. ARM64 侧恒零失效复核", "detail": "分析器核查 ARM64 使用方是否会读到恒零探测结果导致加速路径静默失效，确认安全后才按源符号豁免生成。"},
                    {"stage": "4. 运行时模板无缝承接", "detail": "无 golang.org/x/sys/cpu 依赖时自动套用无依赖 ARM64 HWCAP 运行时模板替代，绝不进入候选优化死循环。"},
                ],
            },
        ],
    }

    return skill_payload, {}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.parse_args()

    out_dir = SITE_DIR / "data"
    fn_dir = out_dir / "fn"
    out_dir.mkdir(parents=True, exist_ok=True)
    fn_dir.mkdir(parents=True, exist_ok=True)

    # Load both corpora
    corpora = [
        ("general", REPO_ROOT),
        ("crypto", REPO_ROOT / "crypto"),
    ]

    all_indexes = {}
    all_csvs = {}
    all_results = {}
    all_stats = {}
    all_assemblies = {}

    for cname, root in corpora:
        all_indexes[cname] = load_json(root / "index.json")
        all_csvs[cname] = {r["实现 ID"]: r for r in load_csv(root / "index.csv")}
        all_results[cname] = load_csv(root / "results.csv")
        all_stats[cname] = load_json(root / "statistics.json")
        all_assemblies[cname] = load_csv(root / "assemblies.csv")

    all_ids = {
        v["variant"]
        for cname in ("general", "crypto")
        for v in all_indexes[cname]["variants"]
    }

    # Build sanitized public Skill precipitation payload
    skill_payload, variant_to_impls = build_skill_data()

    # Index results.csv by (corpus, directory)
    res_by_dir = defaultdict(list)
    for cname in ("general", "crypto"):
        for r in all_results[cname]:
            res_by_dir[(cname, r["目录"])].append(r)

    # Build catalog, per-variant fn/<id>.json, and aggregates
    catalog_items = []
    amd_isa_counts = Counter()
    arm_cpu_counts = Counter()
    domain_counts = Counter()
    project_agg = defaultdict(lambda: {
        "project": "",
        "general": 0,
        "crypto": 0,
        "ported": 0,
        "optimized": 0,
        "retained": 0,
        "unported": 0,
        "official_all": 0,
        "official_partial": 0,
        "official_none": 0,
    })

    # Track directory-level aggregates for benchmarks & verification
    dir_records = {}  # (cname, arm64_dir) -> dict
    gen_route_counts = {"ported": Counter(), "optimized": Counter()}
    unported_reasons = Counter()

    # Check if cpuid tracer variant_id exists; if not, pick first cpuid unported variant
    cpuid_fallback_id = None

    for cname, root in corpora:
        variants = all_indexes[cname]["variants"]
        csv_map = all_csvs[cname]
        prefix = "" if cname == "general" else "crypto/"

        for v in variants:
            vid = v["variant"]
            row = csv_map[vid]
            status = v["status"]
            arm64_rel = v.get("arm64_path") or ""
            arm64_abs = (root / arm64_rel) if arm64_rel else None
            meta_rel = v.get("metadata") or ""
            manifest = load_json(root / meta_rel) if meta_rel and (root / meta_rel).is_file() else None

            if status == "unported":
                unported_reasons[v.get("reason") or "x86 架构专有"] += 1
                if not cpuid_fallback_id and "cpuid" in v["function"].lower():
                    cpuid_fallback_id = vid

            amd_isas = detect_amd64_isas(root, v, row)
            for tag in amd_isas:
                amd_isa_counts[tag] += 1

            cpus = v.get("cpu") or []
            if arm64_rel:
                if not cpus:
                    arm_cpu_counts["v8.0"] += 1
                else:
                    for c in cpus:
                        arm_cpu_counts[c] += 1

            gen_kind = classify_gen_kind(manifest, arm64_abs, status)

            domain = row.get("领域") or ("密码学其他" if cname == "crypto" else "未分类")
            domain_counts[(cname, domain)] += 1

            # Project aggregation
            up_status = v["upstream_arm64_status"]
            for p in v["projects"]:
                pa = project_agg[p]
                pa["project"] = p
                pa[cname] += 1
                pa[status] += 1
                pa[f"official_{up_status}"] += 1

            # Compute ratios strictly against declared baseline
            dir_res = res_by_dir.get((cname, arm64_rel), []) if arm64_rel else []
            ratios_exact = []
            for rr in dir_res:
                if status == "ported" and v.get("baseline") == "pure_go":
                    if rr.get("纯 Go ns（920B）") and rr.get("arm64 汇编 ns（920B）"):
                        ratios_exact.append(float(rr["纯 Go ns（920B）"]) / float(rr["arm64 汇编 ns（920B）"]))
                elif status == "optimized" and rr.get("官方 ns") and rr.get("本目录 ns"):
                    ratios_exact.append(float(rr["官方 ns"]) / float(rr["本目录 ns"]))
                elif status == "ported" and v.get("baseline") == "stdlib" and rr.get("倍数"):
                    ratios_exact.append(float(rr["倍数"]))

            med_x = round(statistics.median(ratios_exact), 2) if ratios_exact else None
            max_x = round(max(ratios_exact), 2) if ratios_exact else None
            min_x = round(min(ratios_exact), 2) if ratios_exact else None

            mut_total = int(row["改动指令的次数"]) if row.get("改动指令的次数") else 0
            mut_killed = int(row["被测试发现的次数"]) if row.get("被测试发现的次数") else 0
            rec_inputs = int(row["记录的测试输入"]) if row.get("记录的测试输入") else 0

            skill_links = variant_to_impls.get(vid, [])

            # Register unique ARM64 directory record
            if arm64_rel:
                dkey = (cname, arm64_rel)
                if dkey not in dir_records:
                    if status in ("ported", "optimized"):
                        gen_route_counts[status][gen_kind] += 1
                    # Find slowest input info
                    slowest = None
                    fastest = None
                    if dir_res:
                        scored = []
                        for rr in dir_res:
                            val = None
                            if status == "ported" and rr.get("纯 Go ns（920B）") and rr.get("arm64 汇编 ns（920B）"):
                                val = float(rr["纯 Go ns（920B）"]) / float(rr["arm64 汇编 ns（920B）"])
                            elif status == "optimized" and rr.get("官方 ns") and rr.get("本目录 ns"):
                                val = float(rr["官方 ns"]) / float(rr["本目录 ns"])
                            if val is not None:
                                scored.append((val, rr))
                        if scored:
                            scored.sort(key=lambda x: x[0])
                            slowest = {
                                "input": scored[0][1]["输入"],
                                "ratio": round(scored[0][0], 2),
                                "ratio_exact": scored[0][0],
                                "base_ns": scored[0][1].get("官方 ns") or scored[0][1].get("纯 Go ns（920B）"),
                                "new_ns": scored[0][1].get("本目录 ns"),
                            }
                            fastest = {
                                "input": scored[-1][1]["输入"],
                                "ratio": round(scored[-1][0], 2),
                                "ratio_exact": scored[-1][0],
                                "base_ns": scored[-1][1].get("官方 ns") or scored[-1][1].get("纯 Go ns（920B）"),
                                "new_ns": scored[-1][1].get("本目录 ns"),
                            }
                    dir_records[dkey] = {
                        "corpus": cname,
                        "dir": prefix + arm64_rel,
                        "raw_dir": arm64_rel,
                        "status": status,
                        "baseline": v.get("baseline"),
                        "domain": domain,
                        "route": row.get("路线") or "",
                        "gen_kind": gen_kind,
                        "cpu": cpus,
                        "functions": [],
                        "variant_ids": [],
                        "projects": set(),
                        "inputs": len(dir_res),
                        "med_x": med_x,
                        "max_x": max_x,
                        "min_x": min_x,
                        "ratios_exact": ratios_exact,
                        "slowest": slowest,
                        "fastest": fastest,
                        "rec_inputs": rec_inputs,
                        "mut_total": mut_total,
                        "mut_killed": mut_killed,
                        "survivors_count": len(manifest.get("survivors") or {}) if manifest and isinstance(manifest.get("survivors"), dict) else 0,
                        "how": (manifest.get("how") or manifest.get("why") or manifest.get("notes") or "") if manifest else "",
                        "retain_class": manifest.get("class", "") if manifest else "",
                        "arm64_fn": v.get("arm64_function") or v["function"],
                    }
                dr = dir_records[dkey]
                if v["function"] not in dr["functions"]:
                    dr["functions"].append(v["function"])
                dr["variant_ids"].append(vid)
                dr["projects"].update(v["projects"])

            # Compact catalog entry
            catalog_items.append({
                "id": vid,
                "corpus": cname,
                "fn": v["function"],
                "arm_fn": v.get("arm64_function") or "",
                "logical": v["logical"],
                "pkg": v["go_package"],
                "sig": v.get("signature") or "",
                "projects": v["projects"],
                "status": status,
                "cat": v["category"],
                "up_arm": up_status,
                "domain": domain,
                "op": row.get("运算") or "",
                "amd_isas": amd_isas,
                "arm_cpus": cpus if cpus else (["v8.0"] if arm64_rel else []),
                "gen": gen_kind,
                "base": v.get("baseline") or "",
                "inputs": len(dir_res),
                "med_x": med_x,
                "max_x": max_x,
                "min_x": min_x,
                "slow": bool(min_x is not None and min_x < 0.95),
                "low_gain": bool(status == "ported" and max_x is not None and max_x <= 1.05),
                "mut_t": mut_total,
                "mut_k": mut_killed,
                "rec": rec_inputs,
                "skill_n": len(skill_links),
                "dir": (prefix + arm64_rel) if arm64_rel else "",
                "reason": v.get("reason") or "",
            })

            # Lazy-loaded per-variant detail JSON
            ver_dir = root / v["path"]
            amd_info = v["files"].get("amd64")
            up_arm_info = v["files"].get("arm64")
            code_tabs = {}
            if amd_info:
                code_tabs["amd64"] = {
                    "file": prefix + v["path"] + "/" + amd_info["file"],
                    "symbol": amd_info["symbol"],
                    "data": read_text_capped(ver_dir / amd_info["file"]),
                }
            if up_arm_info:
                code_tabs["upstream_arm64"] = {
                    "file": prefix + v["path"] + "/" + up_arm_info["file"],
                    "symbol": up_arm_info["symbol"],
                    "data": read_text_capped(ver_dir / up_arm_info["file"]),
                }
            elif v.get("upstream_arm64_path") and (root / v["upstream_arm64_path"]).is_file():
                code_tabs["upstream_arm64"] = {
                    "file": prefix + v["upstream_arm64_path"],
                    "symbol": v.get("arm_symbol") or "",
                    "data": read_text_capped(root / v["upstream_arm64_path"]),
                }
            if arm64_abs and arm64_abs.is_dir():
                s_files = sorted(p for p in arm64_abs.glob("*.s") if not p.name.endswith("_test.s"))
                if s_files:
                    code_tabs["arm64"] = {
                        "file": prefix + arm64_rel + "/" + s_files[0].name,
                        "symbol": v.get("arm64_function") or v["function"],
                        "data": read_text_capped(s_files[0]),
                    }
                decl_files = sorted(
                    p for p in arm64_abs.glob("*.go")
                    if not p.name.endswith("_test.go")
                )
                if decl_files:
                    code_tabs["decl"] = {
                        "file": prefix + arm64_rel + "/" + decl_files[0].name,
                        "data": read_text_capped(decl_files[0], max_lines=160),
                    }
                csrc_dir = arm64_abs / "csrc"
                if csrc_dir.is_dir():
                    c_files = sorted(p for p in csrc_dir.iterdir() if p.is_file() and p.suffix in (".c", ".h", ".py", ".go"))
                    if c_files:
                        code_tabs["csrc"] = {
                            "file": prefix + arm64_rel + "/csrc/" + c_files[0].name,
                            "data": read_text_capped(c_files[0], max_lines=260),
                        }

            bench_rows = []
            for rr in dir_res:
                base_ns = rr.get("官方 ns") or rr.get("纯 Go ns（920B）") or rr.get("标准库 ns（920B）") or rr.get("其他 arm64 汇编 ns（920B）") or ""
                bench_rows.append({
                    "input": rr["输入"],
                    "new_ns": float(rr["本目录 ns"]) if rr.get("本目录 ns") else None,
                    "base_ns": float(base_ns) if base_ns else None,
                    "x86_ns": float(rr["amd64 原版 ns（x86）"]) if rr.get("amd64 原版 ns（x86）") else None,
                    "ratio": float(rr["倍数"]) if rr.get("倍数") else None,
                    "cycles": float(rr["本目录周期数（2.9 GHz）"]) if rr.get("本目录周期数（2.9 GHz）") else None,
                })

            fn_detail = {
                "id": vid,
                "corpus": cname,
                "function": v["function"],
                "arm64_function": v.get("arm64_function") or "",
                "logical": v["logical"],
                "package": v["go_package"],
                "signature": v.get("signature") or "",
                "projects": v["projects"],
                "status": status,
                "category": v["category"],
                "upstream_arm64_status": up_status,
                "upstream_arm64_urls": official_urls(v.get("origins_by_package", [])),
                "amd64_urls": amd64_urls(v.get("origins_by_package", [])),
                "domain": domain,
                "operation": row.get("运算") or "",
                "amd_isas": amd_isas,
                "arm_cpus": cpus,
                "gen_kind": gen_kind,
                "baseline": v.get("baseline"),
                "arm64_dir": (prefix + arm64_rel) if arm64_rel else "",
                "upstream_dir": prefix + v["path"],
                "test_path": prefix + v["test_path"],
                "reason": v.get("reason") or "",
                "license_source": row.get("来源与许可证") or "",
                "manifest": {
                    "core": manifest.get("core", "") if manifest else "",
                    "route": manifest.get("route", "") if manifest else "",
                    "equality": manifest.get("equality", "") if manifest else "",
                    "semantics": manifest.get("semantics", "") if manifest else "",
                    "how": manifest.get("how", "") if manifest else "",
                    "why": manifest.get("why", "") if manifest else "",
                    "notes": manifest.get("notes", "") if manifest else "",
                    "verdict": manifest.get("verdict", "") if manifest else "",
                    "class": manifest.get("class", "") if manifest else "",
                    "survivors": manifest.get("survivors", {}) if manifest else {},
                    "amd64_not_executed": manifest.get("amd64_not_executed", {}) if manifest else {},
                    "gen": manifest.get("gen", []) if manifest else [],
                },
                "verification": {
                    "recorded_inputs": rec_inputs,
                    "mutations_total": mut_total,
                    "mutations_killed": mut_killed,
                    "direct_test": bool(v.get("direct")),
                    "test_note": v.get("test_note", ""),
                },
                "benchmarks": {
                    "med_x": med_x,
                    "max_x": max_x,
                    "min_x": min_x,
                    "rows": bench_rows,
                },
                "origins": [
                    {
                        "project": o["project"],
                        "commit": o["commit"],
                        "package_dir": o.get("package_dir", ""),
                        "has_upstream_arm64": o["has_upstream_arm64"],
                        "evidence": o.get("evidence", ""),
                        "review_note": o.get("review_note", ""),
                        "amd64_files": o.get("amd64_files", []),
                        "arm64_files": o.get("arm64_files", []),
                    }
                    for o in v.get("origins_by_package", [])
                ],
                "skill_impls": skill_links,
                "code": code_tabs,
            }
            (fn_dir / f"{vid}.json").write_text(
                json.dumps(fn_detail, ensure_ascii=False, separators=(",", ":")),
                encoding="utf-8",
            )

    # Fix cpuid tracer variant ID if needed
    if skill_payload and cpuid_fallback_id:
        for tr in skill_payload["tracers"]:
            if tr["key"] == "cpuid" and tr["variant_id"] not in all_ids:
                tr["variant_id"] = cpuid_fallback_id

    # Compute exact domain & project benchmark summaries (pure_go only for ported)
    def compute_domain_bench(target_corpus: str, target_status: str):
        by_dom = defaultdict(list)
        for dr in dir_records.values():
            if dr["corpus"] != target_corpus or dr["status"] != target_status:
                continue
            by_dom[dr["domain"]].append(dr)
        out = []
        for dom, items in sorted(by_dom.items(), key=lambda x: -len(x[1])):
            eligible = [
                d for d in items
                if d["ratios_exact"] and (target_status != "ported" or d["baseline"] == "pure_go")
            ]
            meds = [statistics.median(d["ratios_exact"]) for d in eligible]
            maxs = [max(d["ratios_exact"]) for d in eligible]
            srt = sorted(maxs)
            k = len(srt) // 10
            trimmed = srt[k : len(srt) - k] if k > 0 else srt
            out.append({
                "domain": dom,
                "dirs": len(items),
                "measured_dirs": len(meds),
                "med_of_meds": round(statistics.median(meds), 2) if meds else None,
                "med_of_maxs": round(statistics.median(maxs), 2) if maxs else None,
                "p10_max": round(trimmed[0], 2) if trimmed else None,
                "p90_max": round(trimmed[-1], 2) if trimmed else None,
            })
        return out

    # Official ARM64 vs Optimized ARM64 project-level aggregation
    opt_proj_agg = defaultdict(lambda: {
        "project": "",
        "general_replaced": 0,
        "general_retained": 0,
        "crypto_replaced": 0,
        "crypto_retained": 0,
        "dir_meds": [],
        "dir_maxs": [],
        "dir_mins": [],
        "dirs": [],
    })
    for dr in dir_records.values():
        if dr["status"] not in ("optimized", "retained"):
            continue
        for p in sorted(dr["projects"]):
            op = opt_proj_agg[p]
            op["project"] = p
            key = f"{dr['corpus']}_{'replaced' if dr['status'] == 'optimized' else 'retained'}"
            op[key] += 1
            if dr["status"] == "optimized" and dr["ratios_exact"]:
                op["dir_meds"].append(statistics.median(dr["ratios_exact"]))
                op["dir_maxs"].append(max(dr["ratios_exact"]))
                op["dir_mins"].append(min(dr["ratios_exact"]))
            op["dirs"].append({
                "dir": dr["dir"],
                "corpus": dr["corpus"],
                "status": dr["status"],
                "domain": dr["domain"],
                "fn": dr["functions"][0] if dr["functions"] else dr["arm64_fn"],
                "variant_id": dr["variant_ids"][0],
                "cpu": dr["cpu"],
                "inputs": dr["inputs"],
                "med_x": dr["med_x"],
                "max_x": dr["max_x"],
                "min_x": dr["min_x"],
                "how": dr["how"][:110],
            })

    opt_projects_list = []
    for p, op in opt_proj_agg.items():
        rep = op["general_replaced"] + op["crypto_replaced"]
        ret = op["general_retained"] + op["crypto_retained"]
        opt_projects_list.append({
            "project": p,
            "replaced": rep,
            "retained": ret,
            "total": rep + ret,
            "general_replaced": op["general_replaced"],
            "general_retained": op["general_retained"],
            "crypto_replaced": op["crypto_replaced"],
            "crypto_retained": op["crypto_retained"],
            "med_x": round(statistics.median(op["dir_meds"]), 2) if op["dir_meds"] else None,
            "max_x": round(max(op["dir_maxs"]), 2) if op["dir_maxs"] else None,
            "min_x": round(min(op["dir_mins"]), 2) if op["dir_mins"] else None,
            "dirs": sorted(op["dirs"], key=lambda x: (0 if x["status"] == "optimized" else 1, -(x["med_x"] or 0))),
        })
    opt_projects_list.sort(key=lambda x: (-x["replaced"], -(x["med_x"] or 0), -x["total"]))

    # Compute exact top-level benchmark medians (pure_go only for ported, official_arm64 for optimized)
    def agg_status_bench(cname: str, st: str):
        drs = [d for d in dir_records.values() if d["corpus"] == cname and d["status"] == st]
        eligible = [
            d for d in drs
            if d["ratios_exact"] and (st != "ported" or d["baseline"] == "pure_go")
        ]
        meds = [statistics.median(d["ratios_exact"]) for d in eligible]
        maxs = [max(d["ratios_exact"]) for d in eligible]
        inputs = sum(d["inputs"] for d in eligible)
        return {
            "dirs": len(drs),
            "measured_dirs": len(meds),
            "inputs": inputs,
            "med_of_meds": round(statistics.median(meds), 2) if meds else None,
            "med_of_maxs": round(statistics.median(maxs), 2) if maxs else None,
            "ge_2x_dirs": sum(1 for x in maxs if x >= 2.0),
        }

    bench_summary = {
        "general_ported": agg_status_bench("general", "ported"),
        "crypto_ported": agg_status_bench("crypto", "ported"),
        "general_optimized": agg_status_bench("general", "optimized"),
        "crypto_optimized": agg_status_bench("crypto", "optimized"),
        "general_retained_dirs": sum(1 for d in dir_records.values() if d["corpus"] == "general" and d["status"] == "retained"),
        "crypto_retained_dirs": sum(1 for d in dir_records.values() if d["corpus"] == "crypto" and d["status"] == "retained"),
    }

    # Hardware CSV (382 items)
    hw_rows = load_csv(REPO_ROOT / "docs/hardware.csv")
    hw_items = [
        {
            "category": r["类别"],
            "metric": r["测的是什么"],
            "instr": r["指令或指令组合"],
            "m1": r["920B 第一台"],
            "m2": r["920B 第二台"],
        }
        for r in hw_rows
    ]

    # Defects (60 + 3 + 2 = 65)
    defects = (
        parse_defects_md(REPO_ROOT / "docs/port-defects.md", "amd64", "")
        + parse_defects_md(REPO_ROOT / "docs/opt-defects.md", "official_arm64", "")
        + parse_defects_md(REPO_ROOT / "crypto/docs/opt-defects.md", "official_arm64", "crypto/")
    )

    # Integration (70 projects)
    integration_projects = parse_integration_md(REPO_ROOT / "docs/integration.md")

    # Excluded breakdown
    excl_rows = load_csv(REPO_ROOT / "excluded.csv")
    excl_reasons = Counter(r["reason"] for r in excl_rows if r["reason"] != "cryptography")

    # Verification totals
    total_rec_inputs = sum(d["rec_inputs"] for d in dir_records.values() if d["status"] == "ported")
    total_mut = sum(d["mut_total"] for d in dir_records.values() if d["status"] == "ported")
    total_killed = sum(d["mut_killed"] for d in dir_records.values() if d["status"] == "ported")
    total_survivors = total_mut - total_killed

    # Assemble overview.json
    gen_lay = all_stats["general"]["layout"]
    cry_lay = all_stats["crypto"]["layout"]
    asm_gen_arch = Counter(r["架构"] for r in all_assemblies["general"])
    asm_cry_arch = Counter(r["架构"] for r in all_assemblies["crypto"])

    projects_list = sorted(
        project_agg.values(),
        key=lambda x: (-(x["general"] + x["crypto"]), x["project"].lower()),
    )

    overview = {
        "mode": "public",
        "totals": {
            "archive_variants": all_stats["general"]["archive"]["variants"],
            "merged_variants": all_stats["general"]["deduplication"]["merged_variants"],
            "excluded_non_crypto": sum(excl_reasons.values()),
            "implementations": gen_lay["implementations"] + cry_lay["implementations"],
            "general_implementations": gen_lay["implementations"],
            "crypto_implementations": cry_lay["implementations"],
            "projects": len(project_agg),
            "general_projects": sum(1 for p in project_agg.values() if p["general"] > 0),
            "crypto_projects": sum(1 for p in project_agg.values() if p["crypto"] > 0),
            "bodies_total": gen_lay["bodies"] + cry_lay["bodies"],
            "bodies_amd64": asm_gen_arch["amd64"] + asm_cry_arch["amd64"],
            "bodies_arm64_upstream": asm_gen_arch["arm64"] + asm_cry_arch["arm64"],
            "status": {
                k: gen_lay["status"][k] + cry_lay["status"][k]
                for k in ("ported", "optimized", "retained", "unported")
            },
            "status_general": gen_lay["status"],
            "status_crypto": cry_lay["status"],
            "upstream_arm64": {
                k: gen_lay["upstream_arm64"][k] + cry_lay["upstream_arm64"][k]
                for k in ("all", "partial", "none", "unknown")
            },
            "arm64_dirs_total": gen_lay["arm64_directories"] + cry_lay["arm64_directories"],
            "ported_dirs": bench_summary["general_ported"]["dirs"] + bench_summary["crypto_ported"]["dirs"],
            "optimized_dirs": bench_summary["general_optimized"]["dirs"] + bench_summary["crypto_optimized"]["dirs"],
            "retained_dirs": bench_summary["general_retained_dirs"] + bench_summary["crypto_retained_dirs"],
            "benchmark_inputs": gen_lay["benchmark_inputs"] + cry_lay["benchmark_inputs"],
            "recorded_inputs": total_rec_inputs,
            "mutations_total": total_mut,
            "mutations_killed": total_killed,
            "mutation_kill_rate": round(100.0 * total_killed / total_mut, 2) if total_mut else 0.0,
            "defects_total": len(defects),
            "defects_amd64": sum(1 for d in defects if d["arch"] == "amd64"),
            "defects_official_arm64": sum(1 for d in defects if d["arch"] == "official_arm64"),
            "integration_projects": len(integration_projects),
            "hardware_probes": len(hw_items),
        },
        "benchmarks": bench_summary,
        "gen_routes": {
            "ported": dict(gen_route_counts["ported"]),
            "optimized": dict(gen_route_counts["optimized"]),
        },
        "excluded_reasons": [
            {"key": k, "label": EXCLUDED_REASON_LABELS.get(k, k), "count": v}
            for k, v in excl_reasons.most_common()
        ],
        "unported_reasons": [
            {"reason": k, "count": v} for k, v in unported_reasons.most_common()
        ],
        "amd_isas": [{"label": k, "count": v} for k, v in amd_isa_counts.most_common()],
        "arm_cpus": [
            {"key": k, "label": ARM64_CPU_LABELS.get(k, k), "count": v}
            for k, v in arm_cpu_counts.most_common()
        ],
        "isa_mappings": [
            {"amd64": "AVX-512 掩码 / 压缩 (K1-K7, Z0-Z31)", "arm64": "SVE 谓词向量 (VLA 128b–2048b)", "examples": "memmove, Index, Parquet, roaring 位图"},
            {"amd64": "AVX2 / SSE2 128–256 位向量", "arm64": "NEON 4 执行口 128 位 / SVE 256 位", "examples": "Base58, gonum, spago, checksumNEON"},
            {"amd64": "AVX-512 VNNI (VPDPBUSD)", "arm64": "ASIMDDP 点积 (UDOT / SDOT)", "examples": "weaviate/sourcegraph 向量点积与 L2"},
            {"amd64": "PCLMULQDQ / CRC32Q", "arm64": "PMULL 有限域乘 / CRC32CX 3 路并行", "examples": "crc64nvme, matrixone 批量哈希, AES-GCM"},
            {"amd64": "AES-NI / SHA-NI", "arm64": "AES (AESE+AESMC) / SHA2 / SHA3 / SM3 / SM4", "examples": "gmsm 国密、circl 后量子、Keccak"},
            {"amd64": "LOCK CMPXCHG16B / XADD", "arm64": "LSE2 对齐 LDP (18.4×) / PRFM + LSE", "examples": "loadUint128, gvisor atomicbitops"},
            {"amd64": "BMI2 / ADX (MULXQ, ADCXQ/ADOXQ)", "arm64": "UMULH + 双进位链 ADCS + 整数/NEON 双口", "examples": "math/big 大整数、P-256 / BN256 椭圆曲线"},
            {"amd64": "RDTSC / CPUID / XGETBV", "arm64": "ECV 自同步计数器 / HWCAP + 免生成门禁", "examples": "rdtsc (1.92×) 与 52 条架构专有豁免"},
        ],
        "skill_summary": skill_payload["summary"] if skill_payload else None,
        "top_projects_general": [p for p in projects_list if p["general"] > 0][:16],
        "top_projects_crypto": sorted(
            [p for p in projects_list if p["crypto"] > 0],
            key=lambda x: (-x["crypto"], x["project"].lower()),
        )[:16],
    }

    # Assemble verification.json
    verif_dirs = []
    for dr in dir_records.values():
        verif_dirs.append({
            "corpus": dr["corpus"],
            "dir": dr["dir"],
            "status": dr["status"],
            "domain": dr["domain"],
            "functions": dr["functions"],
            "variant_id": dr["variant_ids"][0],
            "projects": sorted(dr["projects"]),
            "cpu": dr["cpu"],
            "gen_kind": dr["gen_kind"],
            "rec_inputs": dr["rec_inputs"],
            "mut_total": dr["mut_total"],
            "mut_killed": dr["mut_killed"],
            "survivors": dr["survivors_count"],
            "retain_class": dr["retain_class"],
            "inputs": dr["inputs"],
        })
    verif_dirs.sort(key=lambda x: (-x["mut_total"], -x["rec_inputs"], x["dir"]))

    verification = {
        "totals": {
            "all_variants": 1189,
            "upstream_func_pass": 1189,
            "upstream_bench_pass": 1185,
            "upstream_bench_exempt": 4,
            "ported_dirs": bench_summary["general_ported"]["dirs"] + bench_summary["crypto_ported"]["dirs"],
            "optimized_dirs": bench_summary["general_optimized"]["dirs"] + bench_summary["crypto_optimized"]["dirs"],
            "retained_dirs": bench_summary["general_retained_dirs"] + bench_summary["crypto_retained_dirs"],
            "recorded_inputs": total_rec_inputs,
            "mutations_total": total_mut,
            "mutations_killed": total_killed,
            "mutations_survived": total_survivors,
            "mutation_kill_rate": round(100.0 * total_killed / total_mut, 2) if total_mut else 0.0,
            "soak_seeds_port": 60,
            "soak_seeds_opt": 40,
            "sve_widths": "128b / 256b (920B 真机) + 512b / 1024b / 2048b (QEMU)",
            "integration_projects": len(integration_projects),
            "defects_total": len(defects),
        },
        "directories": verif_dirs,
        "integration_projects": integration_projects,
        "defects": defects,
    }

    # Assemble benchmarks.json
    opt_techniques = [
        {
            "title": "SVE 谓词一次消尾部（1–32 字节）",
            "official": "按长度逐位分支，或逐字节循环",
            "gain": "2.2–5.3×",
            "examples": ["memmove", "memclr", "memcpy", "maskAsm", "emitLiteral"],
            "hardware_note": "920B SVE 256 位双执行口，谓词读写消除尾部大量分支预测失败（单次预测失败约 14 周期）。",
        },
        {
            "title": "SVE 比较直接置标志，省掉跨寄存器域搬运",
            "official": "NEON 比较后合并掩码再搬到通用寄存器判断",
            "gain": "1.8–25.2×",
            "examples": ["Index", "IndexString", "IndexByteTwo", "matchLen", "extendMatch"],
            "hardware_note": "920B 向量比较结果送回通用寄存器再分支需 13 周期；SVE 直接置标志消除域穿越延迟。",
        },
        {
            "title": "LSE2 对齐 16 字节 LDP 原子读",
            "official": "LDAXP 独占读，多核读者互相抢缓存行",
            "gain": "18.4×",
            "examples": ["loadUint128", "loadUint128_"],
            "hardware_note": "实测对齐 LDP 仅 0.5 周期且允许共享读；LDAXP 14 周期并在 4 核并发读时抢占缓存行慢 5 倍以上。",
        },
        {
            "title": "PRFM PSTL1KEEP 预取写权限 + LSE 原子指令",
            "official": "裸用单条 LSE 原子指令或 LDAXR/STLXR 循环",
            "gain": "3.0–4.6×",
            "examples": ["andUint32", "andUint64", "orUint32", "xorUint64"],
            "hardware_note": "缓存行不由本核独占时，920B 裸 LSE 会退到 L1 外执行耗时 55.9 ns；先发 PRFM 预取写权限降回 10.7 ns。",
        },
        {
            "title": "宽整数发射多路交错 + 查表双符号解码",
            "official": "逐步骤串行依赖，处理器多数执行口空闲",
            "gain": "1.9–5.0×",
            "examples": ["sequenceDecs_decode", "sequenceDecs_executeSimple_amd64", "buildDtable_asm", "decompress4x_4b_main_loop"],
            "hardware_note": "920B 每周期约 6 条指令，标量 ALU 每周期 4 条；打破串行依赖链即可翻倍吃满发射宽度。",
        },
        {
            "title": "双进位链并行 + 整数/NEON 双口协同",
            "official": "单进位链串行推进，NEON 口空闲",
            "gain": "1.3–5.6×",
            "examples": ["addVV", "subVV", "shlVU", "shrVU", "addVW", "subVW"],
            "hardware_note": "920B 每周期可执行 2 条改标志加减（ADCS/SBCS），两条独立进位链与 NEON 移位可同步推进。",
        },
        {
            "title": "MADD 合并乘加缩短依赖链",
            "official": "乘法与下一步加法分两条指令执行",
            "gain": "1.35–1.92×",
            "examples": ["Sum64", "writeBlocks", "update"],
            "hardware_note": "xxHash 块循环累加器关键路径由官方 MADD+ROR+MUL（6.4 周期）压缩到 MADD+ROR（4 周期）。",
        },
        {
            "title": "加密口与普通口错峰排程 + CRC32CX/PMULL 并行",
            "official": "AES/PMULL 与 EOR3 挤占同一执行口，或逐路串行合并",
            "gain": "1.2–1.85×",
            "examples": ["crc32Int64BatchHash", "updateAsm", "AES-GCM", "SM3/SM4/ML-KEM"],
            "hardware_note": "920B NEON 4 口中仅 2 口做 AES/PMULL、仅 1 口做 EOR3/SHA/SM4；满载时拆普通 EOR 可走另外 2 口。",
        },
    ]

    slow_opt_dirs = []
    retained_dirs_list = []
    opt_dirs_list = []
    ported_dirs_list = []
    for dr in dir_records.values():
        entry = {
            "corpus": dr["corpus"],
            "dir": dr["dir"],
            "status": dr["status"],
            "domain": dr["domain"],
            "functions": dr["functions"],
            "arm64_fn": dr["arm64_fn"],
            "variant_id": dr["variant_ids"][0],
            "projects": sorted(dr["projects"]),
            "cpu": dr["cpu"],
            "gen_kind": dr["gen_kind"],
            "inputs": dr["inputs"],
            "med_x": dr["med_x"],
            "max_x": dr["max_x"],
            "min_x": dr["min_x"],
            "slowest": dr["slowest"],
            "fastest": dr["fastest"],
            "how": dr["how"][:240],
            "retain_class": dr["retain_class"],
        }
        if dr["status"] == "optimized":
            opt_dirs_list.append(entry)
            if dr["slowest"] and dr["slowest"]["ratio_exact"] < 0.95:
                slow_opt_dirs.append(entry)
        elif dr["status"] == "retained":
            retained_dirs_list.append(entry)
        elif dr["status"] == "ported":
            ported_dirs_list.append(entry)

    slow_opt_dirs.sort(key=lambda x: x["slowest"]["ratio_exact"])
    opt_dirs_list.sort(key=lambda x: -(x["med_x"] or 0))
    ported_dirs_list.sort(key=lambda x: -(x["med_x"] or 0))
    retained_dirs_list.sort(key=lambda x: (x["corpus"], x["retain_class"], x["dir"]))

    benchmarks = {
        "summary": bench_summary,
        "opt_projects": opt_projects_list,
        "opt_domains_general": compute_domain_bench("general", "optimized"),
        "opt_domains_crypto": compute_domain_bench("crypto", "optimized"),
        "port_domains_general": compute_domain_bench("general", "ported"),
        "port_domains_crypto": compute_domain_bench("crypto", "ported"),
        "opt_dirs": opt_dirs_list,
        "ported_dirs": ported_dirs_list,
        "slow_opt_dirs": slow_opt_dirs,
        "retained_dirs": retained_dirs_list,
        "techniques": opt_techniques,
        "hardware": {
            "total": len(hw_items),
            "items": hw_items,
            "atomic_contention": [
                {"scenario": "同一字反复加 (单核 L1)", "ldaxr": 11.4, "lse": 10.7, "prfm_lse": 10.7},
                {"scenario": "逐字遍历 8 KB", "ldaxr": 11.4, "lse": 55.9, "prfm_lse": 10.7},
                {"scenario": "步长 64B 遍历 4 MB", "ldaxr": 31.8, "lse": 58.6, "prfm_lse": 12.2},
                {"scenario": "2 线程抢同一字", "ldaxr": 40.0, "lse": 183.0, "prfm_lse": 37.0},
                {"scenario": "4 线程抢同一字", "ldaxr": 72.0, "lse": 218.0, "prfm_lse": 108.0},
                {"scenario": "7 线程抢同一字", "ldaxr": 144.0, "lse": 246.0, "prfm_lse": 207.0},
            ],
            "memory_throughput": [
                {"op": "str q (16B 对齐)", "bytes_per_cycle": 30.2, "note": "最快写入写法 (吞吐倒数 0.53)"},
                {"op": "stp q,q / st1d z (对齐)", "bytes_per_cycle": 26.7, "note": "吞吐倒数 1.2，反而慢于 str q"},
                {"op": "str q (地址 mod 16 = 8)", "bytes_per_cycle": 16.0, "note": "非对齐直接腰斩 (1.0)"},
                {"op": "st1d z (地址 mod 16 = 8)", "bytes_per_cycle": 16.0, "note": "非对齐恶化至 2.0 周期/条"},
                {"op": "ld1d z (32B 对齐)", "bytes_per_cycle": 64.0, "note": "每周期 2 条×32B (0.5)"},
                {"op": "ld1d z (非 32B 对齐)", "bytes_per_cycle": 32.0, "note": "慢一倍，不再快于 ldr q"},
            ],
        },
    }

    catalog_payload = {
        "items": catalog_items,
        "projects": projects_list,
        "domains": [
            {"corpus": c, "domain": d, "count": cnt}
            for (c, d), cnt in sorted(domain_counts.items(), key=lambda x: -x[1])
        ],
        "amd_isas": overview["amd_isas"],
        "arm_cpus": overview["arm_cpus"],
    }

    # Write output JSON files
    files_to_write = {
        "overview.json": overview,
        "catalog.json": catalog_payload,
        "verification.json": verification,
        "benchmarks.json": benchmarks,
        "skill_impact.json": skill_payload,
    }
    for fname, payload in files_to_write.items():
        p = out_dir / fname
        p.write_text(json.dumps(payload, ensure_ascii=False, separators=(",", ":")), encoding="utf-8")
        print(f"wrote {p.relative_to(REPO_ROOT)}: {p.stat().st_size / 1024:.1f} KB")

    print(f"wrote {len(catalog_items)} per-variant files under site/data/fn/")


if __name__ == "__main__":
    main()
