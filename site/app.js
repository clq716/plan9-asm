import {
  bindTooltips,
  renderAnimatedSankeySVG,
  renderSkillRouteSVG,
  renderDomainBenchSVG,
  renderScatterSVG,
  renderInputScalingSVG,
} from "./charts.js";

/* ======================== Data Cache & App State ======================== */
const cache = {
  overview: null,
  catalog: null,
  verification: null,
  benchmarks: null,
  skill: null,
  fn: new Map(),
};

const state = {
  motion: !window.matchMedia("(prefers-reduced-motion: reduce)").matches,
  spotlightIdx: 0,
  verifyStep: 0,
  verifyAuto: true,
  benchView: "opt", // opt | ported
  atomicScenarioIdx: 1, // Default: 逐字遍历 8 KB (55.9ns trap vs 10.7ns PRFM+LSE!)
  skillRouteIdx: 0,
  skillAuto: true,
  tracerKey: "indexbytetwo",
  // Workbench state
  wbOpen: false,
  wbTab: "corpus",
  wbView: "table", // table | scatter
  wbFilter: { q: "", corpus: "all", status: "all", up_arm: "any", amd_isa: "all", arm_cpu: "all" },
  wbPage: 1,
  wbProjQ: "",
  wbExpandedProjs: new Set(),
  wbHwCat: "all",
  wbHwQ: "",
  wbDefMode: "defects", // defects | integration
  wbDefArch: "all",
  wbDefQ: "",
  wbSkillSub: "kernels", // kernels | rules | assets
  wbSkillDom: "all",
  wbSkillQ: "",
  wbSkillPage: 1,
  // Drawer state
  drawerFn: null,
  drawerTab: "perf",
  drawerLeft: "amd64",
  drawerRight: "arm64",
};

const SECTIONS = ["sec-hero", "sec-corpus", "sec-verify", "sec-bench", "sec-skill"];
const STATUS_TAG = {
  ported: ["移植", "t-teal"],
  optimized: ["超官方", "t-blue"],
  retained: ["保留官方", "t-slate"],
  unported: ["不移植", "t-coral"],
};
const GEN_LABEL = { c: "C + c2plan9", cmd: "脚本生成器", hand: "手写汇编", retained: "官方原件", unported: "不移植" };

const VERIFY_STEPS = [
  {
    no: "STEP 01",
    title: "x86 全路径真值录制",
    big: "697,973 组",
    short: "AVX-512 机器跑遍所有分派路径，逐基本块放断点验覆盖",
    detailTitle: "固定 PCG 种子录制跨架构黄金真值（internal/golden）",
    detailText:
      "在支持 AVX-512 的 x86 服务器上执行上游汇编的全部指令集路径（标量/SSE/AVX2/AVX-512），结果须互相一致且与独立 Go 参考一致；随后给原汇编每个基本块轮流下断点，确认测试真实触达加速路径。",
    cmd: "tools/port.py check <目录>",
  },
  {
    no: "STEP 02",
    title: "920B 保护页逐位回放",
    big: "128b–2048b",
    short: "输入输出紧贴不可访问内存页，越界 1 字节即触发段错误",
    detailTitle: "mprotect 内存保护页 + 寄存器随机污染 + 多 SVE 宽度验证",
    detailText:
      "在鲲鹏 920B 上用完全相同的确定性输入回放比对；输入输出紧贴不可访问内存页捕获尾部多读/多写；调用前向通用与向量寄存器填入随机脏值；SVE 实现经 920B（128b/256b）与 QEMU（512b–2048b）全宽度核验。",
    cmd: "go test -count=1 ./corpus/.../arm64",
  },
  {
    no: "STEP 03",
    title: "二进制指令级变异测试",
    big: "99.71% 检出",
    short: "逐条改写编译后的机器码，234,700 次变异捕获 234,008 次",
    detailTitle: "逐指令陷阱覆盖 + NOP / 改寄存器 / 反转分支变异",
    detailText:
      "先将每条编译好的 ARM64 指令替换为陷阱确认 100% 执行覆盖，再逐条替换为 NOP、改写寄存器号或反转条件分支，验证测试断言能否抓出错误。极少数幸存项（692 处）均在 port.json 的 survivors 中逐条审计。",
    cmd: "234,008 killed / 234,700 total",
  },
  {
    no: "STEP 04",
    title: "Soak 压测 + 70 项目回接",
    big: "70 个真实项目",
    short: "60/40 种子双机浸泡 + 实装原仓跑单测与「故意改错检查」",
    detailTitle: "杜绝走纯 Go 回退的假通过：改错检查 + 公开接口实测",
    detailText:
      "移植目录双机换 60 组随机种子浸泡、优化目录双 920B 换 40 组种子浸泡；并将产物实装回 70 个真实开源 Go 项目跑通原仓测试，再故意把接入函数改成返回错值确认单测真的失败。",
    cmd: "docs/integration.md (70 projects)",
  },
];

let timers = [];

/* ======================== Utilities ======================== */
function esc(s) {
  return String(s ?? "")
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}
function fmtNum(n) {
  return n == null ? "—" : Number(n).toLocaleString("en-US");
}
function fmtX(x) {
  return x == null ? "—" : `${Number(x).toFixed(2)}×`;
}
async function fetchJSON(key, url) {
  if (cache[key]) return cache[key];
  const res = await fetch(url);
  if (!res.ok) throw new Error(`加载 ${url} 失败 (${res.status})`);
  const data = await res.json();
  cache[key] = data;
  return data;
}
async function fetchFn(id) {
  if (cache.fn.has(id)) return cache.fn.get(id);
  const res = await fetch(`data/fn/${encodeURIComponent(id)}.json`);
  if (!res.ok) throw new Error(`未找到函数档案 ${id}`);
  const data = await res.json();
  cache.fn.set(id, data);
  return data;
}
function copyText(text, btn) {
  navigator.clipboard?.writeText(text).then(() => {
    if (!btn) return;
    const old = btn.textContent;
    btn.textContent = "已复制 ✓";
    setTimeout(() => (btn.textContent = old), 1200);
  });
}
function highlightPlan9(code) {
  if (!code) return "";
  return code
    .split("\n")
    .map((line) => {
      let s = esc(line);
      const ci = s.indexOf("//");
      let cmt = "";
      if (ci >= 0) {
        cmt = `<span class="tok-cmt">${s.slice(ci)}</span>`;
        s = s.slice(0, ci);
      }
      s = s.replace(/^(\s*)(TEXT|GLOBL|DATA|PCALIGN|#include|#define)\b/g, `$1<span class="tok-dir">$2</span>`);
      s = s.replace(/^(\s*)([A-Za-z_][A-Za-z0-9_]*:)/g, `$1<span class="tok-lbl">$2</span>`);
      s = s.replace(/^(\s+)([A-Z][A-Z0-9._]{1,14})(\s|$)/g, `$1<span class="tok-op">$2</span>$3`);
      s = s.replace(/\b(R\d{1,2}|V\d{1,2}|Z\d{1,2}|P\d|ZR|RSP|SP|FP|AX|BX|CX|DX|SI|DI|BP|R[89]|X\d{1,2}|Y\d{1,2}|K[0-7])\b/g, `<span class="tok-reg">$1</span>`);
      s = s.replace(/(\$?-?0x[0-9a-fA-F]+|\$-?\d+)/g, `<span class="tok-num">$1</span>`);
      return s + cmt;
    })
    .join("\n");
}

/* ======================== Theme, Motion & Keyboard Nav ======================== */
function applyTheme(t) {
  document.documentElement.setAttribute("data-theme", t);
  const btn = document.getElementById("theme-toggle");
  if (btn) btn.textContent = t === "dark" ? "浅色" : "深色";
}
function applyMotion(on) {
  state.motion = on;
  document.body.setAttribute("data-motion", on ? "on" : "off");
  const btn = document.getElementById("motion-toggle");
  if (btn) btn.textContent = on ? "动效：开" : "动效：关";
}

function initGlobalControls() {
  applyTheme(localStorage.getItem("plan9_theme") || "light");
  const savedMotion = localStorage.getItem("plan9_motion");
  applyMotion(savedMotion == null ? state.motion : savedMotion === "on");

  document.getElementById("theme-toggle").addEventListener("click", () => {
    const next = document.documentElement.getAttribute("data-theme") === "dark" ? "light" : "dark";
    applyTheme(next);
    localStorage.setItem("plan9_theme", next);
  });
  document.getElementById("motion-toggle").addEventListener("click", () => {
    applyMotion(!state.motion);
    localStorage.setItem("plan9_motion", state.motion ? "on" : "off");
  });
  document.getElementById("open-workbench").addEventListener("click", () => openWorkbench("corpus"));
  document.getElementById("wb-close").addEventListener("click", closeWorkbench);
  document.getElementById("wb-backdrop").addEventListener("click", (e) => {
    if (e.target.id === "wb-backdrop") closeWorkbench();
  });
  document.getElementById("fn-drawer-backdrop").addEventListener("click", (e) => {
    if (e.target.id === "fn-drawer-backdrop") closeDrawer();
  });

  // Reading progress bar + ScrollSpy
  const prog = document.getElementById("read-progress");
  const updateScroll = () => {
    const docH = document.documentElement.scrollHeight - window.innerHeight;
    const pct = docH > 0 ? Math.min(100, Math.max(0, (window.scrollY / docH) * 100)) : 0;
    prog.style.width = `${pct.toFixed(1)}%`;

    let activeSec = SECTIONS[0];
    const probeY = window.scrollY + 140;
    for (const id of SECTIONS) {
      const el = document.getElementById(id);
      if (el && el.offsetTop <= probeY) activeSec = id;
    }
    document.querySelectorAll(".chap-link").forEach((a) => {
      a.classList.toggle("active", a.getAttribute("data-sec") === activeSec);
    });
  };
  window.addEventListener("scroll", updateScroll, { passive: true });
  setTimeout(updateScroll, 120);

  // Keyboard shortcuts: J/K step sections, Cmd/Ctrl+K open Workbench, ESC close
  document.addEventListener("keydown", (e) => {
    const tag = (e.target.tagName || "").toLowerCase();
    const typing = tag === "input" || tag === "textarea" || tag === "select";

    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
      e.preventDefault();
      state.wbOpen ? closeWorkbench() : openWorkbench("corpus");
      return;
    }
    if (e.key === "Escape") {
      if (!document.getElementById("fn-drawer-backdrop").classList.contains("hidden")) closeDrawer();
      else if (state.wbOpen) closeWorkbench();
      return;
    }
    if (typing || state.wbOpen || !document.getElementById("fn-drawer-backdrop").classList.contains("hidden")) return;

    if (e.key.toLowerCase() === "j" || e.key.toLowerCase() === "k") {
      const probeY = window.scrollY + 120;
      let idx = 0;
      SECTIONS.forEach((id, i) => {
        const el = document.getElementById(id);
        if (el && el.offsetTop <= probeY) idx = i;
      });
      const next = e.key.toLowerCase() === "j" ? Math.min(SECTIONS.length - 1, idx + 1) : Math.max(0, idx - 1);
      document.getElementById(SECTIONS[next])?.scrollIntoView({ behavior: state.motion ? "smooth" : "auto" });
    }
  });
}

/* ======================== Count-Up & Scroll Reveal ======================== */
function runCountUps(root) {
  root.querySelectorAll("[data-count-to]").forEach((el) => {
    const target = parseFloat(el.getAttribute("data-count-to"));
    const decimals = parseInt(el.getAttribute("data-decimals") || "0", 10);
    const suffix = el.getAttribute("data-suffix") || "";
    const format = (v) => (decimals > 0 ? v.toFixed(decimals) : Math.round(v).toLocaleString("en-US")) + suffix;

    if (!state.motion) {
      el.textContent = format(target);
      return;
    }
    const dur = 850;
    const t0 = performance.now();
    const step = (now) => {
      const p = Math.min(1, (now - t0) / dur);
      const eased = 1 - Math.pow(1 - p, 3);
      el.textContent = format(target * eased);
      if (p < 1) requestAnimationFrame(step);
      else el.textContent = format(target); // lock exact final value
    };
    requestAnimationFrame(step);
    // Fallback hard lock in case tab was backgrounded/throttled
    setTimeout(() => (el.textContent = format(target)), dur + 200);
  });
}

function initScrollReveals(root) {
  const els = root.querySelectorAll(".reveal");
  if (!("IntersectionObserver" in window) || !state.motion) {
    els.forEach((el) => el.classList.add("visible"));
    return;
  }
  const io = new IntersectionObserver(
    (entries) => {
      entries.forEach((en) => {
        if (en.isIntersecting) {
          en.target.classList.add("visible");
          io.unobserve(en.target);
        }
      });
    },
    { threshold: 0.12, rootMargin: "0px 0px -40px 0px" }
  );
  els.forEach((el) => io.observe(el));
}

/* ======================== RENDER MAIN NARRATIVE PAGE ======================== */
async function renderMainPage() {
  const [ov, vf, bm, sk] = await Promise.all([
    fetchJSON("overview", "data/overview.json"),
    fetchJSON("verification", "data/verification.json"),
    fetchJSON("benchmarks", "data/benchmarks.json"),
    fetchJSON("skill", "data/skill_impact.json"),
  ]);

  const t = ov.totals;
  const bms = bm.summary;
  const sks = sk.summary;
  const root = document.getElementById("app-root");

  const maxAmd = Math.max(...ov.amd_isas.map((x) => x.count));
  const maxArm = Math.max(...ov.arm_cpus.map((x) => x.count));

  // Curated 4 highest-impact defects for Chapter 02 proof
  const featuredDefects = [
    vf.defects.find((d) => d.title.includes("encodeTokensArchV3")),
    vf.defects.find((d) => d.title.includes("maxBE128")),
    vf.defects.find((d) => d.title.includes("compareAndSwapUint128")),
    vf.defects.find((d) => d.title.includes("doubleTweaks")),
  ].filter(Boolean);

  // Curated 5 standout Official ARM64 vs Optimized ARM64 cases for Chapter 03
  const spotlightOptIds = [
    { id: "v_4096f676646ed949", proj: "bytedance/gopkg", fn: "loadUint128", tech: "LSE2 对齐 LDP 替代 LDAXP 独占读", gain: "18.40×" },
    { id: "v_0f9757632a9f6cc1", proj: "junegunn/fzf", fn: "IndexByteTwo", tech: "SVE 比较直接置标志，省 13 周期跨寄存器搬运", gain: "2.20×" },
    { id: "v_f043370235664ee1", proj: "cespare/xxhash 等 6 项目", fn: "Sum64", tech: "MADD 合并乘加，关键链 6.4 周期 → 4.0 周期", gain: "1.92×" },
    { id: "v_d65c13a4b78fc354", proj: "klauspost/compress", fn: "encodeBlockAsm", tech: "SVE 一次查三路哈希表，免访存排除无效候选", gain: "2.50×" },
    { id: "v_bee6d00320ba5660", proj: "slackhq/nebula", fn: "checksumAVX2 → NEON", tech: "C + c2plan9 全自动产线，1500B 2.90× / 8KB 5.06×", gain: "5.06×" },
  ];

  root.innerHTML = `
    <!-- ==================== HERO MASTHEAD ==================== -->
    <section id="sec-hero" class="hero-sec">
      <div class="masthead-rules">
        <span class="masthead-tag">PLAN9-ASM · GO 跨架构汇编沉淀与迁移增强平台</span>
        <span>鲲鹏 920B 实证 · 131 开源项目 · 快捷键 J / K 翻节</span>
      </div>

      <div class="hero-grid">
        <div>
          <h1 class="hero-h1">沉淀工业界 Go Plan 9 汇编，<br/>打通 <em>ARM64 端到端自动迁移</em></h1>
          <p class="hero-lead">
            从 GitHub 131 个高星 Go 项目中系统清洗 1,189 项跨架构汇编，在 x86 与鲲鹏 920B 双机完成一致性验证与超官方调优，并将通用区核心资产沉淀为 Go 源码迁移 Skill 的算子、规则与验收门禁。
          </p>
          <div style="display:flex;gap:10px;flex-wrap:wrap">
            <a href="#sec-corpus" class="action-link">开始浏览 4 大核心主题 ↓</a>
            <button id="hero-open-wb" class="ctrl-btn" style="height:38px;padding:0 16px" type="button">直接检索 1,189 项语料</button>
          </div>
        </div>

        <div class="hero-metrics">
          <div class="hero-metric">
            <div class="hero-metric-num num"><span data-count-to="${t.general_implementations}">815</span><span class="unit">通用</span></div>
            <div class="hero-metric-label">corpus/ 核心高价值语料</div>
            <div class="hero-metric-note">另单列 ${t.crypto_implementations} 项密码学语料（合计 ${fmtNum(t.implementations)} 实现）</div>
          </div>
          <div class="hero-metric">
            <div class="hero-metric-num num"><span data-count-to="${bms.general_optimized.med_of_meds}" data-decimals="2" data-suffix="×">1.48×</span><span class="unit">超官方</span></div>
            <div class="hero-metric-label">通用区相对官方 ARM64 中位提速</div>
            <div class="hero-metric-note">移植相对纯 Go 中位 <b>${bms.general_ported.med_of_meds}×</b>（峰值中位 ${bms.general_ported.med_of_maxs}×）</div>
          </div>
          <div class="hero-metric">
            <div class="hero-metric-num num"><span data-count-to="${t.mutation_kill_rate}" data-decimals="2" data-suffix="%">99.71%</span></div>
            <div class="hero-metric-label">23.5 万次指令变异检出率</div>
            <div class="hero-metric-note">69.8 万组黄金对拍 · 70 项目回接 · 捉出 ${t.defects_total} 处上游 Bug</div>
          </div>
          <div class="hero-metric coral">
            <div class="hero-metric-num num"><span data-count-to="${sks.kernels_total}">224</span><span class="unit">C 内核</span></div>
            <div class="hero-metric-label">以 C 为中间层沉淀进迁移 Skill</div>
            <div class="hero-metric-note">${sks.kernel_tiers_total} 档位 · ${sks.x86_vector_rows} 向量行 · ${sks.peephole_rules_total} 窥孔 · ${sks.playbooks_total} 篇指南</div>
          </div>
        </div>
      </div>

      <!-- Auto-Spotlighting 4-Chapter Story Strip -->
      <div class="story-rail" id="story-rail">
        <div class="story-card spotlight" data-goto="sec-corpus" data-spot="0">
          <div class="story-no"><span>01 / 语料边界</span><span>↓</span></div>
          <h3>整理了哪些汇编与指令？</h3>
          <p>明确 GitHub 收集门槛、通用与密码学两区定位，梳理 131 个项目与双架构特色指令集。</p>
        </div>
        <div class="story-card" data-goto="sec-verify" data-spot="1">
          <div class="story-no"><span>02 / 正确性证明</span><span>↓</span></div>
          <h3>如何验证双架构一致？</h3>
          <p>x86 黄金录制 + 920B 保护页 + 指令级变异测试，并回接 70 个真实开源项目实测。</p>
        </div>
        <div class="story-card" data-goto="sec-bench" data-spot="2">
          <div class="story-no"><span>03 / 性能差距</span><span>↓</span></div>
          <h3>官方 ARM64 vs 优化版</h3>
          <p>逐一复核 452 个官方 ARM64 目录，用 920B 微架构特性实现中位 1.48× 超越。</p>
        </div>
        <div class="story-card" data-goto="sec-skill" data-spot="3">
          <div class="story-no"><span>04 / 能力沉淀</span><span>↓</span></div>
          <h3>怎样增强迁移 Skill？</h3>
          <p>拆解 6 类资产落盘形态与端到端能力跃升，并给出密码学区的后续安全补齐路线。</p>
        </div>
      </div>
    </section>

    <!-- ==================== CHAPTER 01: CORPUS & ISA ==================== -->
    <section id="sec-corpus" class="chapter-sec">
      <div class="chap-layout">
        <aside class="chap-rail">
          <div class="chap-big-num">01</div>
          <div class="chap-kicker">CORPUS &amp; ISA ATLAS</div>
          <h2 class="chap-title">收了哪些开源汇编？用了哪些特色指令？</h2>
          <p class="chap-thesis">
            以高星真实工程为准入底线，将通用计算与密码学安全明确分区，全量标注 AMD64 与 ARM64 特色指令。
          </p>
          <div class="chap-stat-pill">
            <strong>1,159 / 423</strong>
            独立 AMD64 正文 / 上游 ARM64 正文（SHA-256 全校验）
          </div>
          <button class="action-link" data-open-wb="corpus" type="button">打开 1,189 项全量检索台 →</button>
        </aside>

        <div class="chap-body">
          <!-- Collection Criteria & Two-Partition Positioning -->
          <div class="stage-card reveal">
            <div class="stage-head">
              <div>
                <h3>项目收集门槛与双语料分区定位</h3>
                <p>从真实生产仓库筛选，区分当前高价值主力沉淀区与受安全护栏制约的待攻关区</p>
              </div>
            </div>
            <div class="cols-2">
              <div style="padding:16px 18px;border-radius:10px;background:var(--bg);border:1px solid var(--rule)">
                <div class="mono" style="font-size:11.5px;font-weight:700;color:var(--teal);margin-bottom:10px">开源项目准入规则（最终汇聚 131 个项目）</div>
                <div style="display:flex;flex-direction:column;gap:10px;font-size:13px">
                  <div style="display:flex;gap:10px"><span class="mono" style="color:var(--teal);font-weight:700">01</span><span><strong>源码范围</strong>：GitHub 上的 Go 开源仓库，且实际包含 Plan 9 汇编文件（<code>.s</code>）。</span></div>
                  <div style="display:flex;gap:10px"><span class="mono" style="color:var(--teal);font-weight:700">02</span><span><strong>常规项目门槛</strong>：社区仓库 <strong>Star &gt; 500</strong>，确保算子具备广泛工业复用价值。</span></div>
                  <div style="display:flex;gap:10px"><span class="mono" style="color:var(--teal);font-weight:700">03</span><span><strong>大企业项目放宽</strong>：知名大厂或头部组织维护的开源 Go 项目，门槛放宽至 <strong>Star &gt; 200</strong>。</span></div>
                </div>
              </div>

              <div style="display:flex;flex-direction:column;gap:12px">
                <div style="padding:14px 16px;border-radius:10px;background:var(--teal-soft);border:1px solid var(--teal-rule)">
                  <div style="display:flex;justify-content:space-between;align-items:baseline;flex-wrap:wrap;gap:6px;margin-bottom:6px">
                    <strong class="mono" style="color:var(--teal)">corpus/ · 通用核心高价值区</strong>
                    <span class="mono" style="font-size:11.5px;font-weight:700;color:var(--teal);white-space:nowrap">815 实现 · 105 项目</span>
                  </div>
                  <p style="margin:0;font-size:12.5px;color:var(--ink-2)">
                    全仓最具工程价值的主体。涵盖 AMD64 原版与鲲鹏 920B 性能实测 ARM64 实现；对上游已有官方 ARM64 汇编的目录，均提供与官方版本的同场实测对比，并已系统沉淀进 Go 源码迁移 Skill。
                  </p>
                </div>

                <div style="padding:14px 16px;border-radius:10px;background:var(--coral-soft);border:1px solid var(--coral-rule)">
                  <div style="display:flex;justify-content:space-between;align-items:baseline;flex-wrap:wrap;gap:6px;margin-bottom:6px">
                    <strong class="mono" style="color:var(--coral)">crypto/corpus/ · 密码学隔离区（待攻关）</strong>
                    <span class="mono" style="font-size:11.5px;font-weight:700;color:var(--coral);white-space:nowrap">374 实现 · 51 项目</span>
                  </div>
                  <p style="margin:0;font-size:12.5px;color:var(--ink-2)">
                    涉及加解密与安全底层原语。直接调用 AI 进行汇编调优易触发平台安全告警，反复尝试存在封号风险；因此当前深度优化程度有限，<strong>尚未系统沉淀为 Skill 能力</strong>，单列隔离留作后续专项攻关补齐。
                  </p>
                </div>
              </div>
            </div>
          </div>

          <!-- Animated Sankey Flow -->
          <div class="stage-card reveal">
            <div class="stage-head">
              <div>
                <h3>从 3,145 份原始切片到 1,189 项双架构语料的演化流向</h3>
                <p>悬停曲线查看去重合并、平台剔除与 ARM64 处理归宿；50+ 项目固定 commit 核实后官方覆盖 0 未确认</p>
              </div>
            </div>
            <div class="svg-wrap">${renderAnimatedSankeySVG(t)}</div>
          </div>

          <!-- Dual-Arch Growing ISA Bars + Core Mappings -->
          <div class="stage-card reveal">
            <div class="stage-head">
              <div>
                <h3>双架构特色指令集全景（AMD64 源端 ↔ 鲲鹏 920B 目标端）</h3>
                <p>左侧静态扫描全仓 1,159 份 AMD64 汇编助记符；右侧按 920B 实际 ARM64 特性需求统计</p>
              </div>
              <button class="ctrl-btn" data-open-wb="corpus" type="button">按指令筛选全部函数 →</button>
            </div>
            <div class="cols-2">
              <div>
                <div class="mono" style="font-size:11.5px;font-weight:700;color:var(--ink-muted);margin-bottom:10px">AMD64 源端特色指令集</div>
                <div class="grow-bars">
                  ${ov.amd_isas
                    .slice(0, 8)
                    .map(
                      (x) => `<div class="grow-row interactive" data-wb-amd="${esc(x.label)}">
                      <div class="grow-label mono">${esc(x.label)}</div>
                      <div class="grow-track"><div class="grow-fill" style="--target-w:${(100 * x.count / maxAmd).toFixed(1)}%;background:#475569"></div></div>
                      <div class="grow-val">${x.count}</div>
                    </div>`
                    )
                    .join("")}
                </div>
              </div>
              <div>
                <div class="mono" style="font-size:11.5px;font-weight:700;color:var(--teal);margin-bottom:10px">ARM64 / 鲲鹏 920B 目标端特色指令</div>
                <div class="grow-bars">
                  ${ov.arm_cpus
                    .slice(0, 8)
                    .map(
                      (x) => `<div class="grow-row interactive" data-wb-arm="${esc(x.key)}">
                      <div class="grow-label">${esc(x.label)}</div>
                      <div class="grow-track"><div class="grow-fill" style="--target-w:${(100 * x.count / maxArm).toFixed(1)}%;background:${x.key === "v8.0" ? "var(--teal)" : "var(--blue)"}"></div></div>
                      <div class="grow-val">${x.count}</div>
                    </div>`
                    )
                    .join("")}
                </div>
              </div>
            </div>
            <div style="margin-top:18px;padding-top:16px;border-top:1px solid var(--rule);display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:10px;font-size:12px">
              <div><strong class="mono" style="color:var(--teal)">AVX-512 → SVE</strong><div style="color:var(--ink-muted)">谓词向量消尾部与压缩</div></div>
              <div><strong class="mono" style="color:var(--teal)">VNNI → ASIMDDP</strong><div style="color:var(--ink-muted)">UDOT/SDOT 向量点积</div></div>
              <div><strong class="mono" style="color:var(--teal)">CMPXCHG16B → LSE2</strong><div style="color:var(--ink-muted)">对齐 LDP 原子读 (18.4×)</div></div>
              <div><strong class="mono" style="color:var(--coral)">CPUID → 免生成</strong><div style="color:var(--ink-muted)">52 项转 HWCAP 探测</div></div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- ==================== CHAPTER 02: VERIFICATION ==================== -->
    <section id="sec-verify" class="chapter-sec">
      <div class="chap-layout">
        <aside class="chap-rail">
          <div class="chap-big-num">02</div>
          <div class="chap-kicker">VERIFICATION CLOSED-LOOP</div>
          <h2 class="chap-title">双架构功能如何证明严丝合缝？</h2>
          <p class="chap-thesis">
            零模拟器依赖，用 4 道真机门禁逐级把关；严到能反向揪出上游主流仓库潜伏多年的原版汇编缺陷。
          </p>
          <div class="chap-stat-pill">
            <strong>234,008 / 234,700</strong>
            机器指令级变异被单测精准抓获（99.71%）
          </div>
          <button class="action-link" data-open-wb="defects" type="button">查看 65 缺陷与 70 回接项目 →</button>
        </aside>

        <div class="chap-body">
          <!-- Interactive Animated 4-Stage Verification Pipeline -->
          <div class="stage-card reveal">
            <div class="stage-head">
              <div>
                <h3>四道真机一致性门禁（依次轮播 · 点击任意阶段定格详解）</h3>
                <p>移植目录走 <code>tools/port.py check</code>（x86 + 920B），优化目录走 <code>tools/opt.py check</code>（双 920B 三方对拍）</p>
              </div>
              <span class="mono" style="font-size:12px;color:var(--teal);font-weight:700">1,189 / 1,189 上游双机验收 PASS</span>
            </div>

            <div class="verify-stage-grid" id="verify-stepper">
              ${VERIFY_STEPS.map(
                (st, i) => `<div class="v-node ${i === 0 ? "active" : ""}" data-vstep="${i}">
                  <div class="v-node-num">${st.no}</div>
                  <h4>${esc(st.title)}</h4>
                  <div class="v-big num">${esc(st.big)}</div>
                  <p>${esc(st.short)}</p>
                </div>`
              ).join("")}
            </div>

            <div class="v-detail-box" id="verify-detail">
              <div>
                <h4>${esc(VERIFY_STEPS[0].detailTitle)}</h4>
                <p>${esc(VERIFY_STEPS[0].detailText)}</p>
              </div>
              <code style="color:#fbbf24;font-size:12px;white-space:nowrap">$ ${esc(VERIFY_STEPS[0].cmd)}</code>
            </div>
          </div>

          <!-- Strongest Proof of Rigor: 4 Curated Real Bugs Caught Upstream -->
          <div class="stage-card reveal">
            <div class="stage-head">
              <div>
                <h3>验证强度的硬旁证：反向揪出上游原版汇编 65 处真机 Bug</h3>
                <p>涵盖 60 处 AMD64 原版缺陷与 5 处官方 ARM64 缺陷，全部真机复现，本仓库 ARM64 版本已逐一规避</p>
              </div>
              <button class="ctrl-btn" data-open-wb="defects" type="button">展开全部 65 处缺陷 →</button>
            </div>
            <div class="defect-grid">
              ${featuredDefects
                .map(
                  (d) => `<div class="defect-tile">
                  <div class="mono" style="font-size:11px;font-weight:700;color:${d.arch === "official_arm64" ? "var(--coral)" : "var(--teal)"}">
                    ${d.arch === "official_arm64" ? "官方 ARM64 缺陷" : "上游 AMD64 缺陷"} · ${esc(d.project)}
                  </div>
                  <h4>${esc(d.title.replace(/（[^（）]+）$/, ""))}</h4>
                  <p>${esc(d.summary.slice(0, 118))}${d.summary.length > 118 ? "…" : ""}</p>
                  ${d.arm64_fix ? `<p class="defect-fix">✓ 920B 修复：${esc(d.arm64_fix.slice(0, 88))}</p>` : ""}
                </div>`
                )
                .join("")}
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- ==================== CHAPTER 03: OFFICIAL VS OPTIMIZED ==================== -->
    <section id="sec-bench" class="chapter-sec">
      <div class="chap-layout">
        <aside class="chap-rail">
          <div class="chap-big-num">03</div>
          <div class="chap-kicker">OFFICIAL VS OPTIMIZED</div>
          <h2 class="chap-title">相比官方 ARM64，920B 优化快了多少？</h2>
          <p class="chap-thesis">
            不只把“无 ARM64”的函数补齐，更基于 382 项 920B 微架构实测，对 452 个官方 ARM64 目录逐一复核重构。
          </p>
          <div class="chap-stat-pill">
            <strong>154 替换 / 161 保留</strong>
            通用区超越官方中位 1.48×；80 个目录峰值 ≥2×
          </div>
          <button class="action-link" data-open-wb="projects" type="button">查看 67 个项目完整对比 →</button>
        </aside>

        <div class="chap-body">
          <!-- Main Benchmark Stage with Switcher -->
          <div class="stage-card reveal">
            <div class="stage-head">
              <div>
                <h3>鲲鹏 920B 绑核实测：各领域加速比分布</h3>
                <p>2.9 GHz 交替绑核测速；切换查看「超越官方 ARM64 汇编」与「无官方时移植替代纯 Go」</p>
              </div>
              <div class="seg-tabs" id="bench-view-tabs">
                <button class="seg-btn active" data-bv="opt">官方 ARM64 vs 优化版</button>
                <button class="seg-btn" data-bv="ported">AMD64 移植 vs 纯 Go</button>
              </div>
            </div>

            <div id="bench-dynamic-panel"></div>
          </div>

          <!-- Interactive 920B Hardware Trap Demo (Dark Console Panel) -->
          <div class="stage-dark reveal">
            <div class="stage-head">
              <div>
                <h3>为什么能比官方 ARM64 更快？— 920B 原子指令陷阱实测演示</h3>
                <p>通用 ARM64 代码盲用 LSE 单条原子指令在跨缓存行场景暴跌至 58.6 ns；先发 <code>PRFM PSTL1KEEP</code> 预取写权限立即降回 12.2 ns</p>
              </div>
              <div class="seg-tabs" id="atomic-tabs">
                ${["单核 L1 反复加", "遍历 8 KB", "跨缓存行 4 MB", "2 线程争用"]
                  .map((lbl, idx) => `<button class="seg-btn ${idx === 1 ? "active" : ""}" data-ascen="${idx}">${lbl}</button>`)
                  .join("")}
              </div>
            </div>
            <div id="atomic-bars" class="atomic-demo-bars"></div>
            <div style="margin-top:16px;padding-top:12px;border-top:1px solid var(--code-rule);display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:10px;font-size:12.5px;color:var(--code-muted)">
              <span>同类微架构发现共 <strong style="color:#2dd4bf">382 项</strong>（含 <code>str q</code> 30.2 B/c 反超 <code>stp q,q</code> 26.7 B/c、LSE2 <code>LDP</code> 提速 18.4× 等）</span>
              <button class="ctrl-btn" data-open-wb="hardware" type="button">查阅全部 382 项 920B 硬件数据 →</button>
            </div>
          </div>

          <!-- 5 Representative Click-to-Inspect Official Project Wins -->
          <div class="stage-card reveal">
            <div class="stage-head">
              <div>
                <h3>代表性官方项目性能跃升（点击行直接打开逐输入缩放图与双栏源码）</h3>
                <p>诚实披露：通用区另有 24 个目录在极短输入下 &lt;0.95×、161 个官方实现经实测已最优而理性保留</p>
              </div>
            </div>
            <div class="spotlight-list">
              ${spotlightOptIds
                .map(
                  (it) => `<div class="spot-row" data-open-fn="${esc(it.id)}">
                  <div>
                    <div class="mono" style="font-weight:700;font-size:13.5px">${esc(it.fn)}</div>
                    <div style="font-size:11.5px;color:var(--ink-muted)">${esc(it.proj)}</div>
                  </div>
                  <div style="font-size:12.5px;color:var(--ink-2)">${esc(it.tech)}</div>
                  <div class="spot-x num">${esc(it.gain)}</div>
                  <div style="text-align:right;font-size:12px;color:var(--teal);font-weight:650">看曲线与源码 →</div>
                </div>`
                )
                .join("")}
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- ==================== CHAPTER 04: SKILL PRECIPITATION ==================== -->
    <section id="sec-skill" class="chapter-sec">
      <div class="chap-layout">
        <aside class="chap-rail">
          <div class="chap-big-num">04</div>
          <div class="chap-kicker">C-CENTRIC SKILL PRECIPITATION</div>
          <h2 class="chap-title">如何以 C 为中间层沉淀进 Skill？</h2>
          <p class="chap-thesis">
            最新架构彻底淘汰单项目整函数汇编库与静态整核识别，转而以<strong>通用 C 内核 + 整函数直译 C + 专题 Playbook 写 C</strong>三层收敛，统一经标准 Clang + <code>c2plan9</code> 受控生成。
          </p>
          <div class="chap-stat-pill">
            <strong>224 内核 · 379 档位</strong>
            181 向量行 · 62 窥孔 · 17 验证模板 · 12 步交付
          </div>
          <button class="action-link" data-open-wb="skill" type="button">查看沉淀规模分布 →</button>
        </aside>

        <div class="chap-body">
          <!-- Animated 3-Route Skill Precipitation Architecture (Dark Console) -->
          <div class="stage-dark reveal">
            <div class="stage-head">
              <div>
                <h3>最新三层收敛沉淀路径（自动轮播 · 点击定格）</h3>
                <p>一切实现统一以 freestanding C 为中间语言收口至 Clang + <code>c2plan9</code>；下方 6 类资产卡同步联动高亮</p>
              </div>
              <div class="seg-tabs" id="skill-route-tabs">
                <button class="seg-btn active" data-sroute="0">路径 1：通用 C 内核</button>
                <button class="seg-btn" data-sroute="1">路径 2：直译 C + 窥孔</button>
                <button class="seg-btn" data-sroute="2">路径 3：Playbook + 门禁</button>
              </div>
            </div>
            <div id="skill-route-svg" class="svg-wrap"></div>
          </div>

          <!-- 5 Admission Redlines -->
          <div class="stage-card reveal">
            <div class="stage-head">
              <div>
                <h3>语料沉淀到 Skill 的 5 项准入红线（为何淘汰单项目整函数汇编库？）</h3>
                <p>单项目整函数汇编强耦合原接口与布局，重复命中同一来源无法证明通用迁移能力；新资产仅在离线通过以下 5 道硬门槛后方可合入通用 C 内核库</p>
              </div>
            </div>
            <div style="display:grid;grid-template-columns:repeat(5,minmax(0,1fr));gap:10px" class="redlines-grid">
              ${sk.admission_redlines
                .map(
                  (r) => `<div style="padding:12px 13px;border-radius:8px;background:var(--bg);border:1px solid var(--rule);border-top:2.5px solid var(--teal)">
                  <div class="mono" style="font-size:11px;font-weight:700;color:var(--teal)">REDLINE ${r.no}</div>
                  <div style="font-weight:700;font-size:13px;margin:4px 0">${esc(r.title)}</div>
                  <div style="font-size:12px;color:var(--ink-muted);line-height:1.5">${esc(r.desc)}</div>
                </div>`
                )
                .join("")}
            </div>
          </div>

          <!-- 6 Precipitation Forms (Clean Compact Cards Linked to Route Highlight) -->
          <div class="skill-form-grid reveal" id="skill-forms-grid">
            ${sk.forms
              .map(
                (fm, idx) => `<div class="s-card" data-fidx="${idx}">
                <div class="s-num">形态 ${fm.step}</div>
                <h4>${esc(fm.title)}</h4>
                <div class="s-big num">${esc(fm.count_label.split("·")[0].trim())}</div>
                <p>${esc(fm.desc.slice(0, 78))}…</p>
                <div class="s-path">${esc(fm.path)}</div>
              </div>`
              )
              .join("")}
          </div>

          <!-- Interactive 5-Case Lifecycle Tracer -->
          <div class="stage-dark reveal">
            <div class="stage-head">
              <div>
                <h3>五类真实场景生命周期溯源（对照最新三层收敛路线）</h3>
                <p>区分「入通用 C 内核库」「走整函数直译 C」「仅 AVX-512 走 Playbook 补写 C」与「硬件探测免生成门禁」</p>
              </div>
              <div class="seg-tabs" id="tracer-tabs">
                ${sk.tracers.map((tr) => `<button class="seg-btn ${tr.key === state.tracerKey ? "active" : ""}" data-tkey="${esc(tr.key)}">${esc(tr.title.split(" ")[0])}</button>`).join("")}
              </div>
            </div>
            <div id="tracer-stage"></div>
          </div>

          <!-- Before -> After Capability Comparison -->
          <div class="stage-card reveal">
            <div class="stage-head">
              <div>
                <h3>演进前 vs 当前架构：Skill 端到端迁移能力的 6 维跃升</h3>
                <p>结合消融实测与大规模工程回归验证的真实能力对比</p>
              </div>
            </div>
            <div class="ba-list">
              ${sk.capabilities_before_after
                .map(
                  (c) => `<div class="ba-row">
                  <div class="ba-dim">${esc(c.dimension)}</div>
                  <div class="ba-before"><strong style="color:var(--ink-subtle)">演进前：</strong>${esc(c.before)}</div>
                  <div class="ba-arrow">→</div>
                  <div class="ba-after">${esc(c.after)}<br/><span class="ba-ev">实证：${esc(c.evidence)}</span></div>
                </div>`
                )
                .join("")}
            </div>
          </div>

          <!-- Honest Next-Step Roadmap: Crypto Corpus Constraint -->
          <div class="stage-card reveal" style="border-left:4px solid var(--coral);background:var(--coral-soft)">
            <div style="display:flex;justify-content:space-between;align-items:flex-start;gap:14px;flex-wrap:wrap">
              <div>
                <div class="mono" style="font-size:11.5px;font-weight:700;color:var(--coral);margin-bottom:4px">ROADMAP · 下一阶段重点补齐方向</div>
                <h3 style="margin:0 0 6px;font-size:16.5px">密码学分区（<code>crypto/corpus/</code>，374 项）的合规沉淀与后续路线</h3>
                <p style="margin:0;font-size:13px;color:var(--ink-2);max-width:780px">
                  加解密与安全底层汇编直接交给在线大模型优化易触发安全策略告警，多次尝试甚至存在账号受限风险；当前 <code>crypto/corpus/</code> 优化深度仍明显低于通用区，尚未完成向迁移 Skill 的系统沉淀。后续将把重心从“在线模型手写”切换为<strong>离线按合规流程验证沉淀为通用多档 C 内核（结合 ARMv8 AES/PMULL/SHA2/SHA3/SM3/SM4 扩展，保持常量时间与逐位一致）</strong>，同时持续推进 SVE+NEON 双档平滑降级与新型鲲鹏处理器适配。
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  `;

  // Bind Hero & Story Cards
  document.getElementById("hero-open-wb").addEventListener("click", () => openWorkbench("corpus"));
  root.querySelectorAll("[data-goto]").forEach((el) =>
    el.addEventListener("click", () => {
      document.getElementById(el.getAttribute("data-goto"))?.scrollIntoView({ behavior: state.motion ? "smooth" : "auto" });
    })
  );

  // Story Rail auto-spotlight
  const storyCards = [...root.querySelectorAll(".story-card")];
  let storyPaused = false;
  storyCards.forEach((c, idx) => {
    c.addEventListener("mouseenter", () => {
      storyPaused = true;
      storyCards.forEach((x, i) => x.classList.toggle("spotlight", i === idx));
    });
    c.addEventListener("mouseleave", () => (storyPaused = false));
  });
  timers.push(
    setInterval(() => {
      if (!state.motion || storyPaused) return;
      state.spotlightIdx = (state.spotlightIdx + 1) % storyCards.length;
      storyCards.forEach((x, i) => x.classList.toggle("spotlight", i === state.spotlightIdx));
    }, 3200)
  );

  // Chapter 01 ISA bar click -> opens Workbench pre-filtered!
  root.querySelectorAll("[data-wb-amd]").forEach((el) =>
    el.addEventListener("click", () => {
      state.wbFilter = { q: "", corpus: "all", status: "all", up_arm: "any", amd_isa: el.getAttribute("data-wb-amd"), arm_cpu: "all" };
      state.wbPage = 1;
      openWorkbench("corpus");
    })
  );
  root.querySelectorAll("[data-wb-arm]").forEach((el) =>
    el.addEventListener("click", () => {
      state.wbFilter = { q: "", corpus: "all", status: "all", up_arm: "any", amd_isa: "all", arm_cpu: el.getAttribute("data-wb-arm") };
      state.wbPage = 1;
      openWorkbench("corpus");
    })
  );

  // Chapter 02 Verification Stepper
  const setVerifyStep = (idx) => {
    state.verifyStep = idx;
    root.querySelectorAll(".v-node").forEach((el, i) => el.classList.toggle("active", i === idx));
    const st = VERIFY_STEPS[idx];
    const box = document.getElementById("verify-detail");
    if (box) {
      box.innerHTML = `<div><h4>${esc(st.detailTitle)}</h4><p>${esc(st.detailText)}</p></div><code style="color:#fbbf24;font-size:12px;white-space:nowrap">$ ${esc(st.cmd)}</code>`;
    }
  };
  root.querySelectorAll(".v-node").forEach((el) =>
    el.addEventListener("click", () => {
      state.verifyAuto = false;
      setVerifyStep(parseInt(el.getAttribute("data-vstep"), 10));
    })
  );
  timers.push(
    setInterval(() => {
      if (!state.motion || !state.verifyAuto) return;
      setVerifyStep((state.verifyStep + 1) % VERIFY_STEPS.length);
    }, 4200)
  );

  // Chapter 03 Benchmark View Switcher
  const renderBenchDynamic = () => {
    const el = document.getElementById("bench-dynamic-panel");
    if (state.benchView === "opt") {
      el.innerHTML = `
        <div class="bench-hero-row" style="margin-bottom:18px">
          <div class="bench-hero-tile"><div class="big num">${bms.general_optimized.med_of_meds}×</div><div class="lbl">通用区相对官方 ARM64 中位加速</div><div class="sub">154 替换目录 · 1,419 组输入 · 峰值中位 ${bms.general_optimized.med_of_maxs}×</div></div>
          <div class="bench-hero-tile"><div class="big num">${bms.general_optimized.ge_2x_dirs} 目录</div><div class="lbl">峰值达到官方汇编 2 倍以上</div><div class="sub">最高达 18.4× (LSE2) 与 25.2× (SVE 查找)</div></div>
          <div class="bench-hero-tile coral"><div class="big num">${bms.crypto_optimized.med_of_meds}×</div><div class="lbl">密码学区当前中位加速</div><div class="sub">96 目录 · 受 AI 安全拦截限制优化度偏低，待后续补齐</div></div>
        </div>
        <div class="svg-wrap">${renderDomainBenchSVG(bm.opt_domains_general, "#0f766e")}</div>`;
    } else {
      el.innerHTML = `
        <div class="bench-hero-row" style="margin-bottom:18px">
          <div class="bench-hero-tile"><div class="big num">${bms.general_ported.med_of_meds}×</div><div class="lbl">通用区移植相对纯 Go 中位加速</div><div class="sub">${bms.general_ported.measured_dirs} 纯 Go 对照目录 · ${fmtNum(bms.general_ported.inputs)} 组输入</div></div>
          <div class="bench-hero-tile"><div class="big num">${bms.general_ported.med_of_maxs}×</div><div class="lbl">最好输入加速倍数中位数</div><div class="sub">${bms.general_ported.ge_2x_dirs} 个目录峰值达到纯 Go 2 倍以上</div></div>
          <div class="bench-hero-tile coral"><div class="big num">${bms.crypto_ported.med_of_meds}×</div><div class="lbl">密码学区移植相对纯 Go 中位数</div><div class="sub">214 目录 · 469 组输入（待后续进一步深化调优）</div></div>
        </div>
        <div class="svg-wrap">${renderDomainBenchSVG(bm.port_domains_general, "#0369a1")}</div>`;
    }
    bindTooltips(el);
  };
  renderBenchDynamic();
  root.querySelectorAll("[data-bv]").forEach((b) =>
    b.addEventListener("click", () => {
      state.benchView = b.getAttribute("data-bv");
      root.querySelectorAll("[data-bv]").forEach((x) => x.classList.toggle("active", x === b));
      renderBenchDynamic();
    })
  );

  // Chapter 03 Interactive Atomic Contention Switch
  const renderAtomicDemo = (idx) => {
    state.atomicScenarioIdx = idx;
    const d = bm.hardware.atomic_contention[idx];
    const maxV = Math.max(d.ldaxr, d.lse, d.prfm_lse, 65);
    const box = document.getElementById("atomic-bars");
    const mkRow = (lbl, val, color, note) => `
      <div class="atomic-row">
        <div style="font-size:12.5px;color:#cbd5e1;font-weight:600">${lbl}</div>
        <div class="atomic-track"><div class="atomic-fill" style="width:${(100 * val / maxV).toFixed(1)}%;background:${color}"></div></div>
        <div class="mono" style="text-align:right;font-weight:700;color:${color}">${val} ns</div>
      </div>
      <div style="font-size:11.5px;color:var(--code-muted);margin:-8px 0 4px 177px">${note}</div>`;
    box.innerHTML =
      mkRow("官方 LDAXR / STLXR", d.ldaxr, "#94a3b8", "独占访问循环，无高并发时较稳但多核重排开销高") +
      mkRow("裸用单条 LSE 原子指令", d.lse, "#fb8159", "缓存行非本核独占时退回 L1 外执行，出现严重性能陷阱") +
      mkRow("PRFM 预取 + LSE（优化）", d.prfm_lse, "#2dd4bf", "先用 PRFM PSTL1KEEP 取得写权限，延迟直降并保持原子简洁性");
  };
  renderAtomicDemo(state.atomicScenarioIdx);
  root.querySelectorAll("[data-ascen]").forEach((b) =>
    b.addEventListener("click", () => {
      root.querySelectorAll("[data-ascen]").forEach((x) => x.classList.toggle("active", x === b));
      renderAtomicDemo(parseInt(b.getAttribute("data-ascen"), 10));
    })
  );

  // Chapter 04 Animated 3-Route Skill SVG + Linked 6 Cards
  const routeCardGroups = [
    [0, 4, 5], // Route 1: Generic C Kernels + Verification Templates + 12-step Delivery
    [1, 3, 5], // Route 2: Translated C & Peephole + Static Analysis + 12-step Delivery
    [2, 4, 5], // Route 3: Playbooks & Primitives + Runtime/Verification + 12-step Delivery
  ];
  const renderSkillRoute = (idx) => {
    state.skillRouteIdx = idx;
    root.querySelectorAll("[data-sroute]").forEach((b) => b.classList.toggle("active", parseInt(b.getAttribute("data-sroute"), 10) === idx));
    const wrap = document.getElementById("skill-route-svg");
    wrap.innerHTML = renderSkillRouteSVG(idx);
    wrap.querySelectorAll("[data-skill-route]").forEach((g) =>
      g.addEventListener("click", () => {
        state.skillAuto = false;
        renderSkillRoute(parseInt(g.getAttribute("data-skill-route"), 10));
      })
    );
    const litSet = new Set(routeCardGroups[idx]);
    root.querySelectorAll("#skill-forms-grid .s-card").forEach((card, ci) => {
      card.classList.toggle("lit", litSet.has(ci));
      card.classList.toggle("dim", !litSet.has(ci));
    });
  };
  renderSkillRoute(0);
  root.querySelectorAll("[data-sroute]").forEach((b) =>
    b.addEventListener("click", () => {
      state.skillAuto = false;
      renderSkillRoute(parseInt(b.getAttribute("data-sroute"), 10));
    })
  );
  timers.push(
    setInterval(() => {
      if (!state.motion || !state.skillAuto) return;
      renderSkillRoute((state.skillRouteIdx + 1) % 3);
    }, 4500)
  );

  // Chapter 04 Interactive 5-Case Lifecycle Tracer
  const renderTracer = (key) => {
    state.tracerKey = key;
    root.querySelectorAll("[data-tkey]").forEach((b) => b.classList.toggle("active", b.getAttribute("data-tkey") === key));
    const tr = sk.tracers.find((x) => x.key === key) || sk.tracers[0];
    const stage = document.getElementById("tracer-stage");
    stage.innerHTML = `
      <div style="display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:10px">
        <div style="display:flex;align-items:center;gap:10px;flex-wrap:wrap">
          <span class="tag t-teal">${esc(tr.badge)}</span>
          <strong class="mono" style="color:#f8fafc">${esc(tr.title)}</strong>
          <span class="mono" style="font-size:12px;color:var(--code-muted)">${esc(tr.variant_id)}</span>
        </div>
        <button class="ctrl-btn ctrl-primary" data-open-fn="${esc(tr.variant_id)}" type="button">打开该函数完整档案与源码 →</button>
      </div>
      <div class="tracer-steps">
        ${tr.steps.map((st) => `<div class="tracer-step"><h5>${esc(st.stage)}</h5><p>${esc(st.detail)}</p></div>`).join("")}
      </div>`;
    stage.querySelectorAll("[data-open-fn]").forEach((el) =>
      el.addEventListener("click", () => openDrawer(el.getAttribute("data-open-fn")))
    );
  };
  renderTracer(state.tracerKey);
  root.querySelectorAll("[data-tkey]").forEach((b) =>
    b.addEventListener("click", () => renderTracer(b.getAttribute("data-tkey")))
  );

  // Bind all workbench openers & fn-drawer openers
  root.querySelectorAll("[data-open-wb]").forEach((el) =>
    el.addEventListener("click", () => openWorkbench(el.getAttribute("data-open-wb")))
  );
  root.querySelectorAll("[data-open-fn]").forEach((el) =>
    el.addEventListener("click", () => openDrawer(el.getAttribute("data-open-fn")))
  );

  bindTooltips(root);
  runCountUps(root);
  initScrollReveals(root);
}

/* ======================== ON-DEMAND FULL DATA WORKBENCH ======================== */
async function openWorkbench(tab = "corpus") {
  state.wbOpen = true;
  state.wbTab = tab;
  document.getElementById("wb-backdrop").classList.remove("hidden");
  document.body.style.overflow = "hidden";
  document.querySelectorAll("#wb-tabs .seg-btn").forEach((b) => {
    b.classList.toggle("active", b.getAttribute("data-wbtab") === tab);
  });
  await renderWorkbenchBody();
}

function closeWorkbench() {
  state.wbOpen = false;
  document.getElementById("wb-backdrop").classList.add("hidden");
  if (document.getElementById("fn-drawer-backdrop").classList.contains("hidden")) {
    document.body.style.overflow = "";
  }
}

document.querySelectorAll("#wb-tabs .seg-btn").forEach((b) =>
  b.addEventListener("click", () => openWorkbench(b.getAttribute("data-wbtab")))
);

async function renderWorkbenchBody() {
  const body = document.getElementById("wb-body");
  body.innerHTML = `<div class="loading-shell"><div class="spinner"></div><p>加载全量数据中…</p></div>`;

  if (state.wbTab === "corpus") {
    const [ov, cat] = await Promise.all([
      fetchJSON("overview", "data/overview.json"),
      fetchJSON("catalog", "data/catalog.json"),
    ]);
    const f = state.wbFilter;
    const q = f.q.trim().toLowerCase();
    const list = cat.items.filter((it) => {
      if (f.corpus !== "all" && it.corpus !== f.corpus) return false;
      if (f.status !== "all" && it.status !== f.status) return false;
      if (f.up_arm !== "any" && it.up_arm !== f.up_arm) return false;
      if (f.amd_isa !== "all" && !it.amd_isas.includes(f.amd_isa)) return false;
      if (f.arm_cpu !== "all" && !it.arm_cpus.includes(f.arm_cpu)) return false;
      if (q && !`${it.fn} ${it.id} ${it.projects.join(" ")} ${it.domain} ${it.pkg}`.toLowerCase().includes(q)) return false;
      return true;
    });
    list.sort((a, b) => (b.med_x ?? -1) - (a.med_x ?? -1));
    const pSize = 25;
    const tPages = Math.max(1, Math.ceil(list.length / pSize));
    if (state.wbPage > tPages) state.wbPage = 1;
    const rows = list.slice((state.wbPage - 1) * pSize, state.wbPage * pSize);

    body.innerHTML = `
      <div class="filter-bar">
        <input id="wb-q" class="input input-search" value="${esc(f.q)}" placeholder="搜索函数名、ID (v_...)、来源项目、包名或算法领域…" />
        <select id="wb-corp" class="select">
          <option value="all" ${f.corpus === "all" ? "selected" : ""}>全部分区 (1,189)</option>
          <option value="general" ${f.corpus === "general" ? "selected" : ""}>corpus/ 通用区 (815)</option>
          <option value="crypto" ${f.corpus === "crypto" ? "selected" : ""}>crypto/ 密码学区 (374)</option>
        </select>
        <select id="wb-st" class="select">
          <option value="all" ${f.status === "all" ? "selected" : ""}>全部状态</option>
          <option value="ported" ${f.status === "ported" ? "selected" : ""}>移植 ported (653)</option>
          <option value="optimized" ${f.status === "optimized" ? "selected" : ""}>超官方优化 (282)</option>
          <option value="retained" ${f.status === "retained" ? "selected" : ""}>保留官方 (202)</option>
          <option value="unported" ${f.status === "unported" ? "selected" : ""}>专有不移植 (52)</option>
        </select>
        <select id="wb-up" class="select">
          <option value="any" ${f.up_arm === "any" ? "selected" : ""}>官方 ARM64: 全部</option>
          <option value="all" ${f.up_arm === "all" ? "selected" : ""}>全部来源有 (562)</option>
          <option value="partial" ${f.up_arm === "partial" ? "selected" : ""}>部分来源有 (41)</option>
          <option value="none" ${f.up_arm === "none" ? "selected" : ""}>无官方 (586)</option>
        </select>
        <select id="wb-amd" class="select" style="max-width:165px">
          <option value="all">AMD64 指令: 全部</option>
          ${ov.amd_isas.map((x) => `<option value="${esc(x.label)}" ${f.amd_isa === x.label ? "selected" : ""}>${esc(x.label)} (${x.count})</option>`).join("")}
        </select>
        <select id="wb-arm" class="select" style="max-width:170px">
          <option value="all">ARM64 特性: 全部</option>
          ${ov.arm_cpus.map((x) => `<option value="${esc(x.key)}" ${f.arm_cpu === x.key ? "selected" : ""}>${esc(x.label)} (${x.count})</option>`).join("")}
        </select>
        <button id="wb-reset" class="ctrl-btn" type="button">重置</button>
      </div>
      <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:10px;flex-wrap:wrap;gap:8px">
        <span style="font-size:13px;color:var(--ink-muted)">命中 <strong style="color:var(--ink)">${fmtNum(list.length)}</strong> / 1,189 项（点击任意行或散点打开源码与曲线抽屉）</span>
        <div class="seg-tabs">
          <button class="seg-btn ${state.wbView === "table" ? "active" : ""}" data-wbv="table">明细表</button>
          <button class="seg-btn ${state.wbView === "scatter" ? "active" : ""}" data-wbv="scatter">权衡散点图</button>
        </div>
      </div>
      ${
        state.wbView === "scatter"
          ? `<div class="stage-card"><div class="svg-wrap">${renderScatterSVG(list)}</div></div>`
          : `<div class="table-wrap"><table>
              <thead><tr><th>函数与 ID</th><th>官方项目与分类</th><th>AMD64 特色指令</th><th>ARM64 特性</th><th>处置</th><th class="num">中位倍数</th><th class="num">最低 – 最高</th></tr></thead>
              <tbody>
                ${rows
                  .map((it) => {
                    const [lbl, cls] = STATUS_TAG[it.status] || [it.status, "t-slate"];
                    return `<tr class="clickable" data-open-fn="${esc(it.id)}">
                      <td><div class="mono" style="font-weight:700">${esc(it.fn)}</div><div class="mono" style="font-size:11px;color:var(--ink-subtle)">${esc(it.id)} · ${it.corpus === "crypto" ? "crypto" : "corpus"}</div></td>
                      <td><div>${esc(it.projects[0])}${it.projects.length > 1 ? ` <span style="color:var(--ink-subtle)">+${it.projects.length - 1}</span>` : ""}</div><div style="font-size:11.5px;color:var(--ink-muted)">${esc(it.domain)}</div></td>
                      <td>${it.amd_isas.slice(0, 2).map((x) => `<span class="tag t-mono">${esc(x)}</span>`).join(" ")}</td>
                      <td>${it.arm_cpus.slice(0, 2).map((x) => `<span class="tag t-mono">${esc(x)}</span>`).join(" ") || "—"}</td>
                      <td><span class="tag ${cls}">${lbl}</span></td>
                      <td class="num" style="font-weight:700;color:var(--teal)">${fmtX(it.med_x)}</td>
                      <td class="num mono" style="font-size:11.5px">${it.min_x != null ? `${it.min_x.toFixed(2)}× – <b>${it.max_x.toFixed(2)}×</b>` : "—"}</td>
                    </tr>`;
                  })
                  .join("")}
              </tbody>
            </table></div>
            <div style="display:flex;justify-content:space-between;align-items:center;margin-top:12px;font-size:12.5px;color:var(--ink-muted)">
              <span>第 <b>${state.wbPage}</b> / ${tPages} 页</span>
              <div style="display:flex;gap:8px">
                <button id="wb-prev" class="ctrl-btn" ${state.wbPage <= 1 ? "disabled" : ""}>上一页</button>
                <button id="wb-next" class="ctrl-btn" ${state.wbPage >= tPages ? "disabled" : ""}>下一页</button>
              </div>
            </div>`
      }`;

    let t0 = null;
    document.getElementById("wb-q").addEventListener("input", (e) => {
      f.q = e.target.value;
      state.wbPage = 1;
      clearTimeout(t0);
      t0 = setTimeout(renderWorkbenchBody, 160);
    });
    const bs = (id, k) =>
      document.getElementById(id).addEventListener("change", (e) => {
        f[k] = e.target.value;
        state.wbPage = 1;
        renderWorkbenchBody();
      });
    bs("wb-corp", "corpus");
    bs("wb-st", "status");
    bs("wb-up", "up_arm");
    bs("wb-amd", "amd_isa");
    bs("wb-arm", "arm_cpu");
    document.getElementById("wb-reset").addEventListener("click", () => {
      state.wbFilter = { q: "", corpus: "all", status: "all", up_arm: "any", amd_isa: "all", arm_cpu: "all" };
      state.wbPage = 1;
      renderWorkbenchBody();
    });
    body.querySelectorAll("[data-wbv]").forEach((b) =>
      b.addEventListener("click", () => {
        state.wbView = b.getAttribute("data-wbv");
        renderWorkbenchBody();
      })
    );
    document.getElementById("wb-prev")?.addEventListener("click", () => {
      state.wbPage = Math.max(1, state.wbPage - 1);
      renderWorkbenchBody();
    });
    document.getElementById("wb-next")?.addEventListener("click", () => {
      state.wbPage = Math.min(tPages, state.wbPage + 1);
      renderWorkbenchBody();
    });
  } else if (state.wbTab === "projects") {
    const bm = await fetchJSON("benchmarks", "data/benchmarks.json");
    const q = state.wbProjQ.trim().toLowerCase();
    const list = bm.opt_projects.filter((p) => !q || p.project.toLowerCase().includes(q));
    body.innerHTML = `
      <div class="filter-bar">
        <input id="wb-pq" class="input input-search" value="${esc(state.wbProjQ)}" placeholder="搜索 67 个带官方 ARM64 的开源项目…" />
        <span style="font-size:12.5px;color:var(--ink-muted)">共 <b>${list.length}</b> 个项目，点击展开函数明细与优化手法</span>
      </div>
      <div class="table-wrap"><table>
        <thead><tr><th>官方项目</th><th class="num">替换超越</th><th class="num">保留官方</th><th class="num">中位倍数</th><th class="num">最高倍数</th><th class="num">最慢输入</th><th>操作</th></tr></thead>
        <tbody>
          ${list
            .map((p) => {
              const open = state.wbExpandedProjs.has(p.project);
              return `
                <tr class="clickable" data-wb-proj="${esc(p.project)}">
                  <td class="mono" style="font-weight:700">${esc(p.project)}</td>
                  <td class="num"><span class="tag t-blue">${p.replaced}</span></td>
                  <td class="num"><span class="tag t-slate">${p.retained}</span></td>
                  <td class="num" style="font-weight:700;color:var(--teal)">${fmtX(p.med_x)}</td>
                  <td class="num" style="font-weight:700">${fmtX(p.max_x)}</td>
                  <td class="num" style="color:${p.min_x != null && p.min_x < 0.95 ? "var(--coral)" : "var(--ink-muted)"}">${fmtX(p.min_x)}</td>
                  <td><span class="ctrl-btn" style="height:26px;font-size:11.5px">${open ? "收起 ▲" : "展开 ▼"}</span></td>
                </tr>
                ${
                  open
                    ? `<tr><td colspan="7" style="background:var(--surface-2);padding:10px 14px">
                        <table><thead><tr><th>函数</th><th>状态 / 特性</th><th class="num">中位</th><th class="num">最低–最高</th><th>优化做法或保留理由</th></tr></thead><tbody>
                        ${p.dirs
                          .map((d) => `<tr class="clickable" data-open-fn="${esc(d.variant_id)}">
                            <td class="mono" style="font-weight:650">${esc(d.fn)}</td>
                            <td><span class="tag ${d.status === "optimized" ? "t-blue" : "t-slate"}">${d.status === "optimized" ? "超官方" : "保留"}</span> ${(d.cpu || []).map((c) => `<span class="tag t-mono">${esc(c)}</span>`).join(" ")}</td>
                            <td class="num" style="font-weight:700">${fmtX(d.med_x)}</td>
                            <td class="num mono">${d.min_x != null ? `${d.min_x.toFixed(2)}×–${d.max_x.toFixed(2)}×` : "—"}</td>
                            <td style="font-size:12px">${esc(d.how)}</td>
                          </tr>`)
                          .join("")}
                        </tbody></table>
                      </td></tr>`
                    : ""
                }`;
            })
            .join("")}
        </tbody>
      </table></div>`;
    let t0 = null;
    document.getElementById("wb-pq").addEventListener("input", (e) => {
      state.wbProjQ = e.target.value;
      clearTimeout(t0);
      t0 = setTimeout(renderWorkbenchBody, 160);
    });
    body.querySelectorAll("[data-wb-proj]").forEach((tr) =>
      tr.addEventListener("click", () => {
        const p = tr.getAttribute("data-wb-proj");
        state.wbExpandedProjs.has(p) ? state.wbExpandedProjs.delete(p) : state.wbExpandedProjs.add(p);
        renderWorkbenchBody();
      })
    );
  } else if (state.wbTab === "hardware") {
    const bm = await fetchJSON("benchmarks", "data/benchmarks.json");
    const cats = [...new Set(bm.hardware.items.map((x) => x.category))];
    const q = state.wbHwQ.trim().toLowerCase();
    const list = bm.hardware.items.filter((x) => (state.wbHwCat === "all" || x.category === state.wbHwCat) && (!q || `${x.category} ${x.metric} ${x.instr}`.toLowerCase().includes(q)));
    body.innerHTML = `
      <div class="filter-bar">
        <input id="wb-hq" class="input input-search" value="${esc(state.wbHwQ)}" placeholder="搜索 382 项 920B 指令延迟/吞吐/执行口测量（如 madd / st1d / pmull / cas / ldp）…" />
        <select id="wb-hcat" class="select">
          <option value="all">全部类别 (382)</option>
          ${cats.map((c) => `<option value="${esc(c)}" ${state.wbHwCat === c ? "selected" : ""}>${esc(c)}</option>`).join("")}
        </select>
        <span style="font-size:12.5px;color:var(--ink-muted)">命中 <b>${list.length}</b> 项（两台 920B 独立交叉核验，误差 ≤7%）</span>
      </div>
      <div class="table-wrap"><table>
        <thead><tr><th>类别</th><th>测量项</th><th>指令或指令组合</th><th class="num">920B 第一台</th><th class="num">920B 第二台</th></tr></thead>
        <tbody>
          ${list.map((r) => `<tr><td><span class="tag t-mono">${esc(r.category)}</span></td><td>${esc(r.metric)}</td><td class="mono">${esc(r.instr)}</td><td class="num mono">${esc(r.m1)}</td><td class="num mono">${esc(r.m2)}</td></tr>`).join("")}
        </tbody>
      </table></div>`;
    let t0 = null;
    document.getElementById("wb-hq").addEventListener("input", (e) => {
      state.wbHwQ = e.target.value;
      clearTimeout(t0);
      t0 = setTimeout(renderWorkbenchBody, 160);
    });
    document.getElementById("wb-hcat").addEventListener("change", (e) => {
      state.wbHwCat = e.target.value;
      renderWorkbenchBody();
    });
  } else if (state.wbTab === "defects") {
    const vf = await fetchJSON("verification", "data/verification.json");
    const q = state.wbDefQ.trim().toLowerCase();
    let contentHtml = "";
    if (state.wbDefMode === "defects") {
      const list = vf.defects.filter(
        (d) => (state.wbDefArch === "all" || d.arch === state.wbDefArch) && (!q || `${d.title} ${d.project} ${d.summary}`.toLowerCase().includes(q))
      );
      contentHtml = `<div class="defect-grid">${list
        .map(
          (d) => `<div class="defect-tile">
          <div class="mono" style="font-size:11px;font-weight:700;color:${d.arch === "official_arm64" ? "var(--coral)" : "var(--teal)"}">${d.arch === "official_arm64" ? "官方 ARM64" : "上游 AMD64"} · ${esc(d.category)} · ${esc(d.project)}</div>
          <h4>${esc(d.title)}</h4>
          <p>${esc(d.summary)}</p>
          ${d.evidence ? `<p style="margin-top:6px;font-size:12px"><strong>复现证据：</strong>${esc(d.evidence)}</p>` : ""}
          ${d.arm64_fix ? `<p class="defect-fix">✓ 920B 处理：${esc(d.arm64_fix)}</p>` : ""}
        </div>`
        )
        .join("")}</div>`;
    } else {
      const list = vf.integration_projects.filter((p) => !q || `${p.project} ${p.summary} ${p.speed_note}`.toLowerCase().includes(q));
      contentHtml = `<div class="table-wrap"><table>
        <thead><tr><th>上游项目</th><th>固定提交</th><th class="num">接入目录</th><th class="num">仅单测调用</th><th>920B 公开接口实测摘要</th></tr></thead>
        <tbody>
          ${list.map((p) => `<tr><td class="mono" style="font-weight:700">${esc(p.project)}</td><td class="mono">${esc(p.commit)}</td><td class="num" style="font-weight:700;color:var(--teal)">${p.integrated_dirs}</td><td class="num">${p.unreachable_dirs}</td><td style="font-size:12px">${esc(p.speed_note || p.summary)}</td></tr>`).join("")}
        </tbody>
      </table></div>`;
    }
    body.innerHTML = `
      <div class="filter-bar">
        <div class="seg-tabs">
          <button class="seg-btn ${state.wbDefMode === "defects" ? "active" : ""}" data-wdm="defects">65 处上游原版缺陷</button>
          <button class="seg-btn ${state.wbDefMode === "integration" ? "active" : ""}" data-wdm="integration">70 个真实回接项目</button>
        </div>
        <input id="wb-dq" class="input input-search" value="${esc(state.wbDefQ)}" placeholder="按项目或函数名搜索…" />
        ${
          state.wbDefMode === "defects"
            ? `<select id="wb-darch" class="select">
                <option value="all" ${state.wbDefArch === "all" ? "selected" : ""}>全部架构 (65)</option>
                <option value="amd64" ${state.wbDefArch === "amd64" ? "selected" : ""}>AMD64 原版 (60)</option>
                <option value="official_arm64" ${state.wbDefArch === "official_arm64" ? "selected" : ""}>官方 ARM64 (5)</option>
              </select>`
            : ""
        }
      </div>
      ${contentHtml}`;
    body.querySelectorAll("[data-wdm]").forEach((b) =>
      b.addEventListener("click", () => {
        state.wbDefMode = b.getAttribute("data-wdm");
        renderWorkbenchBody();
      })
    );
    let t0 = null;
    document.getElementById("wb-dq").addEventListener("input", (e) => {
      state.wbDefQ = e.target.value;
      clearTimeout(t0);
      t0 = setTimeout(renderWorkbenchBody, 160);
    });
    document.getElementById("wb-darch")?.addEventListener("change", (e) => {
      state.wbDefArch = e.target.value;
      renderWorkbenchBody();
    });
  } else {
    const sk = await fetchJSON("skill", "data/skill_impact.json");
    const s = sk.summary;
    const isPublic = sk.mode !== "internal" || !sk.kernels.length;
    if (isPublic) {
      const maxDom = Math.max(1, ...sk.kernels_by_domain.map((d) => d.count));
      const tierEntries = Object.entries(s.kernel_tiers || {});
      const maxTier = Math.max(1, ...tierEntries.map(([, v]) => v));
      body.innerHTML = `
        <div class="cols-2" style="margin-bottom:16px">
          <div class="stage-card" style="padding:18px">
            <h4 style="margin:0 0 12px">通用 C 内核按算法域分布（共 ${s.kernels_total} 个内核，${s.const_parameterized_kernels} 个支持常数参数化）</h4>
            <div class="grow-bars">
              ${sk.kernels_by_domain
                .map(
                  (d) => `<div class="grow-row">
                  <div class="grow-label">${esc(d.label)}</div>
                  <div class="grow-track"><div class="grow-fill instant" style="--target-w:${(100 * d.count / maxDom).toFixed(1)}%;background:var(--teal)"></div></div>
                  <div class="grow-val">${d.count}</div>
                </div>`
                )
                .join("")}
            </div>
          </div>
          <div class="stage-card" style="padding:18px">
            <h4 style="margin:0 0 12px">多档位 C 源码分布（共 ${s.kernel_tiers_total} 个编译档位）</h4>
            <div class="grow-bars">
              ${tierEntries
                .map(
                  ([k, v]) => `<div class="grow-row">
                  <div class="grow-label mono">${esc(k)}</div>
                  <div class="grow-track"><div class="grow-fill instant" style="--target-w:${(100 * v / maxTier).toFixed(1)}%;background:${k === "sve" ? "var(--blue)" : "var(--teal)"}"></div></div>
                  <div class="grow-val">${v}</div>
                </div>`
                )
                .join("")}
            </div>
          </div>
        </div>
        <div class="stage-card" style="padding:18px">
          <h4 style="margin:0 0 12px">公开版迁移能力指标汇总（已脱敏内部路径与明细表）</h4>
          <div class="cols-3">
            <div><strong style="color:var(--teal)">静态分析与直译层</strong><ul style="margin:6px 0 0;padding-left:18px;font-size:12.5px;color:var(--ink-2);line-height:1.7"><li>AMD64 静态指令建模：<b>${s.analysis_families}</b> 指令族 · <b>${s.analysis_forms}</b> 形态</li><li>SSE–AVX2 向量直译表：<b>${s.x86_vector_rows}</b> 行（<b>${s.x86_vector_mnemonics}</b> 助记符）</li><li>数据流窥孔规则：<b>${s.peephole_rules_total}</b> 条（实测提速 1.116×）</li></ul></div>
            <div><strong style="color:var(--teal)">复用与手写引导层</strong><ul style="margin:6px 0 0;padding-left:18px;font-size:12.5px;color:var(--ink-2);line-height:1.7"><li>声明式签名视图：<b>${s.signature_views_total}</b> 种展开规则</li><li>共享 ACLE 原语头：<b>${s.primitives_total}</b> 组 · ABI0 模板 <b>${s.abi_patterns_total}</b> 类</li><li>模型手写 C 专题指南：<b>${s.playbooks_total}</b> 篇 Playbook</li></ul></div>
            <div><strong style="color:var(--teal)">验证与交付门禁层</strong><ul style="margin:6px 0 0;padding-left:18px;font-size:12.5px;color:var(--ink-2);line-height:1.7"><li>自动化验证驱动：<b>${s.test_templates_total}</b> 套模板（保护页 + 还原验证）</li><li>单包固定交付状态机：<b>${s.deliver_steps}</b> 步无人值守闭环</li><li>代码生成收口：标准 Clang + <code>c2plan9</code>（严禁手改 .s）</li></ul></div>
          </div>
        </div>`;
    } else {
      const q = state.wbSkillQ.trim().toLowerCase();
      let tbl = "";
      if (state.wbSkillSub === "kernels") {
        const list = sk.kernels.filter(
          (k) => (state.wbSkillDom === "all" || k.domain === state.wbSkillDom) && (!q || `${k.id} ${k.go_sig} ${k.title} ${k.tiers.join(" ")}`.toLowerCase().includes(q))
        );
        const pSize = 25;
        const tPages = Math.max(1, Math.ceil(list.length / pSize));
        if (state.wbSkillPage > tPages) state.wbSkillPage = 1;
        const rows = list.slice((state.wbSkillPage - 1) * pSize, state.wbSkillPage * pSize);
        tbl = `
          <div class="table-wrap"><table>
            <thead><tr><th>通用 C 内核 ID</th><th>算法域</th><th>标准 Go 签名</th><th>多档位 C 源码 (${s.kernel_tiers_total} 档)</th><th>参数化</th></tr></thead>
            <tbody>
              ${rows
                .map(
                  (k) => `<tr>
                  <td class="mono" style="font-weight:700">${esc(k.id)}</td>
                  <td><span class="tag t-mono">${esc(k.domain_label)}</span></td>
                  <td class="mono" style="font-size:11.5px">${esc(k.go_sig)}</td>
                  <td>${k.tiers.map((t) => `<span class="tag ${t === "sve" ? "t-blue" : t === "neon" ? "t-teal" : "t-slate"}">${esc(t)}.c</span>`).join(" ")}</td>
                  <td>${k.has_constants ? `<span class="tag t-teal">constants</span>` : `<span style="color:var(--ink-subtle)">—</span>`}</td>
                </tr>`
                )
                .join("")}
            </tbody>
          </table></div>`;
      } else {
        const list = sk.peephole_rules.filter((r) => !q || `${r.id} ${r.kind} ${r.find} ${r.target}`.toLowerCase().includes(q));
        tbl = `<div class="table-wrap"><table>
          <thead><tr><th>规则 ID (${s.peephole_rules_total})</th><th>类型</th><th>匹配的数据流模式</th><th>改写为 ARM64 原语</th><th class="num">位宽</th></tr></thead>
          <tbody>
            ${list.map((r) => `<tr><td class="mono" style="font-weight:700">${esc(r.id)}</td><td><span class="tag t-mono">${esc(r.kind)}</span></td><td class="mono" style="font-size:11.5px">${esc(r.find)}</td><td class="mono" style="font-size:11.5px;color:var(--teal)">${esc(r.target)}</td><td class="num mono">${r.bits ? `${r.bits}b` : "—"}</td></tr>`).join("")}
          </tbody>
        </table></div>`;
      }
      body.innerHTML = tbl;
    }
  }

  bindTooltips(body);
  body.querySelectorAll("[data-open-fn]").forEach((el) =>
    el.addEventListener("click", (e) => {
      e.stopPropagation();
      openDrawer(el.getAttribute("data-open-fn"));
    })
  );
}

/* ======================== SINGLE FUNCTION DETAIL DRAWER ======================== */
async function openDrawer(id) {
  const backdrop = document.getElementById("fn-drawer-backdrop");
  const content = document.getElementById("fn-drawer-content");
  backdrop.classList.remove("hidden");
  document.body.style.overflow = "hidden";
  content.innerHTML = `<div class="loading-shell"><div class="spinner"></div><p>正在装载 ${esc(id)} 双架构源码与实测曲线…</p></div>`;
  try {
    const fn = await fetchFn(id);
    state.drawerFn = fn;
    state.drawerTab = "perf";
    state.drawerLeft = fn.code.amd64 ? "amd64" : Object.keys(fn.code)[0] || "";
    state.drawerRight = fn.code.arm64 ? "arm64" : fn.code.upstream_arm64 ? "upstream_arm64" : fn.code.decl ? "decl" : "";
    renderDrawer();
  } catch (err) {
    content.innerHTML = `<p style="color:var(--coral)">${esc(err.message)}</p>`;
  }
}

function closeDrawer() {
  document.getElementById("fn-drawer-backdrop").classList.add("hidden");
  if (!state.wbOpen) document.body.style.overflow = "";
}

function renderDrawer() {
  const fn = state.drawerFn;
  if (!fn) return;
  const content = document.getElementById("fn-drawer-content");
  const baseLabel = fn.baseline === "official_arm64" ? "官方 ARM64" : fn.baseline === "pure_go" ? "纯 Go 参考" : fn.baseline === "stdlib" ? "Go 标准库" : "对照基线";
  const [stLbl, stCls] = STATUS_TAG[fn.status] || [fn.status, "t-slate"];

  let tabHtml = "";
  if (state.drawerTab === "perf") {
    const bm = fn.benchmarks;
    const note = fn.manifest.how || fn.manifest.notes || fn.manifest.why || fn.reason;
    tabHtml = `
      ${
        bm.med_x != null
          ? `<div class="cols-4" style="margin-bottom:14px">
              <div class="stage-card" style="padding:12px 14px"><div style="font-size:11.5px;color:var(--ink-muted)">对照基线</div><div style="font-weight:700;font-size:16px;margin-top:4px">${esc(baseLabel)}</div></div>
              <div class="stage-card" style="padding:12px 14px"><div style="font-size:11.5px;color:var(--ink-muted)">中位加速</div><div class="mono" style="font-weight:800;font-size:21px;color:var(--teal);margin-top:2px">${fmtX(bm.med_x)}</div></div>
              <div class="stage-card" style="padding:12px 14px"><div style="font-size:11.5px;color:var(--ink-muted)">最好输入</div><div class="mono" style="font-weight:800;font-size:21px;margin-top:2px">${fmtX(bm.max_x)}</div></div>
              <div class="stage-card" style="padding:12px 14px"><div style="font-size:11.5px;color:var(--ink-muted)">最慢输入</div><div class="mono" style="font-weight:800;font-size:21px;color:${bm.min_x < 0.95 ? "var(--coral)" : "var(--ink)"};margin-top:2px">${fmtX(bm.min_x)}</div></div>
            </div>`
          : ""
      }
      ${note ? `<div style="padding:12px 14px;border-radius:8px;background:var(--teal-soft);border:1px solid var(--teal-rule);font-size:12.5px;margin-bottom:14px"><strong>实现与权衡说明：</strong>${esc(note)}</div>` : ""}
      ${bm.rows.length ? `<div class="stage-card" style="padding:16px;margin-bottom:14px"><div class="svg-wrap">${renderInputScalingSVG(bm.rows, baseLabel)}</div></div>` : ""}
      ${
        bm.rows.length
          ? `<div class="table-wrap"><table>
              <thead><tr><th>输入规模</th><th class="num">${esc(baseLabel)} (ns)</th><th class="num">本目录 ARM64 (ns)</th><th class="num">加速倍数</th><th class="num">2.9GHz 周期</th><th class="num">x86 原版参考 (ns)</th></tr></thead>
              <tbody>${bm.rows
                .map(
                  (r) => `<tr>
                  <td class="mono">${esc(r.input)}</td>
                  <td class="num">${r.base_ns ?? "—"}</td>
                  <td class="num" style="font-weight:700">${r.new_ns ?? "—"}</td>
                  <td class="num" style="font-weight:700;color:${r.ratio != null && r.ratio < 0.95 ? "var(--coral)" : "var(--teal)"}">${r.ratio != null ? fmtX(r.ratio) : "—"}</td>
                  <td class="num">${r.cycles ?? "—"}</td>
                  <td class="num" style="color:var(--ink-subtle)">${r.x86_ns ?? "—"}</td>
                </tr>`
                )
                .join("")}</tbody>
            </table></div>`
          : ""
      }`;
  } else if (state.drawerTab === "code") {
    const leftKeys = ["amd64", "upstream_arm64"].filter((k) => fn.code[k]?.data);
    const rightKeys = ["arm64", "csrc", "decl", "upstream_arm64"].filter((k) => fn.code[k]?.data);
    if (!leftKeys.includes(state.drawerLeft)) state.drawerLeft = leftKeys[0] || "";
    if (!rightKeys.includes(state.drawerRight)) state.drawerRight = rightKeys[0] || "";
    const labels = { amd64: "上游 AMD64 .s", upstream_arm64: "官方 ARM64 .s", arm64: "最终 ARM64 .s", csrc: "生成源码 csrc/", decl: "Go 声明契约" };
    const mkPane = (side, keys, active) => {
      const it = fn.code[active];
      const txt = it?.data?.text || "// 无对应文件";
      return `<div class="code-pane">
        <div class="code-header">
          <div>${keys.map((k) => `<button class="code-tab ${k === active ? "active" : ""}" data-cs="${side}" data-ck="${k}">${labels[k]}</button>`).join("")}</div>
          <button class="code-tab" data-copy-side="${side}">复制</button>
        </div>
        <pre class="code-pre">${active.includes("64") ? highlightPlan9(txt) : esc(txt)}</pre>
      </div>`;
    };
    tabHtml = `<div class="code-grid">${mkPane("left", leftKeys, state.drawerLeft)}${mkPane("right", rightKeys, state.drawerRight)}</div>`;
  } else {
    const vf = fn.verification;
    const rate = vf.mutations_total ? `${((100 * vf.mutations_killed) / vf.mutations_total).toFixed(2)}%` : "—";
    tabHtml = `
      <div class="cols-4" style="margin-bottom:14px">
        <div class="stage-card" style="padding:12px 14px"><div style="font-size:11.5px;color:var(--ink-muted)">黄金录制输入</div><div class="mono" style="font-weight:800;font-size:20px">${fmtNum(vf.recorded_inputs)}</div></div>
        <div class="stage-card" style="padding:12px 14px"><div style="font-size:11.5px;color:var(--ink-muted)">指令变异次数</div><div class="mono" style="font-weight:800;font-size:20px">${fmtNum(vf.mutations_total)}</div></div>
        <div class="stage-card" style="padding:12px 14px"><div style="font-size:11.5px;color:var(--ink-muted)">变异检出率</div><div class="mono" style="font-weight:800;font-size:20px;color:var(--teal)">${rate}</div></div>
        <div class="stage-card" style="padding:12px 14px"><div style="font-size:11.5px;color:var(--ink-muted)">实现路线</div><div class="mono" style="font-weight:700;font-size:16px;margin-top:4px">${esc(GEN_LABEL[fn.gen_kind] || fn.gen_kind)}</div></div>
      </div>
      <div class="table-wrap" style="margin-bottom:14px"><table>
        <thead><tr><th>上游来源项目</th><th>固定 Commit</th><th>官方 ARM64</th><th>核查证据</th></tr></thead>
        <tbody>
          ${fn.origins
            .map(
              (o) => `<tr>
              <td><strong>${esc(o.project)}</strong><div class="mono" style="font-size:11px;color:var(--ink-subtle)">${esc(o.package_dir)}</div></td>
              <td class="mono">${esc(o.commit.slice(0, 10))}</td>
              <td>${o.has_upstream_arm64 ? `<span class="tag t-teal">有官方汇编</span>` : `<span class="tag t-slate">无完整对应</span>`}</td>
              <td style="font-size:12px"><code>${esc(o.evidence)}</code>${o.review_note ? ` — ${esc(o.review_note)}` : ""}</td>
            </tr>`
            )
            .join("")}
        </tbody>
      </table></div>`;
  }

  content.innerHTML = `
    <div class="drawer-top">
      <div>
        <div style="display:flex;gap:6px;flex-wrap:wrap;margin-bottom:6px">
          <span class="tag ${stCls}">${stLbl}</span>
          <span class="tag t-mono">${fn.corpus === "crypto" ? "crypto/corpus" : "corpus"}</span>
          <span class="tag t-mono">${esc(fn.domain)}</span>
          <span class="tag t-mono">${esc(GEN_LABEL[fn.gen_kind] || fn.gen_kind)}</span>
        </div>
        <h2 class="mono" style="margin:0;font-size:21px">${esc(fn.function)}${fn.arm64_function && fn.arm64_function !== fn.function ? ` → ${esc(fn.arm64_function)}` : ""}</h2>
        <div class="mono" style="font-size:12px;color:var(--ink-muted);margin-top:4px">${esc(fn.id)} · ${esc(fn.projects.join(", "))}</div>
        <div style="display:flex;gap:8px;flex-wrap:wrap;margin-top:10px">
          <button class="cmd-chip" data-copy="python3 tools/corpus.py ${esc(fn.id)}">$ python3 tools/corpus.py ${esc(fn.id)}</button>
          ${fn.arm64_dir ? `<button class="cmd-chip" data-copy="go test -count=1 -v ./${esc(fn.arm64_dir)}">$ go test ./${esc(fn.arm64_dir)}</button>` : ""}
        </div>
      </div>
      <button id="drawer-close" class="ctrl-btn" type="button">关闭 ESC</button>
    </div>
    <div style="margin-bottom:14px">
      <div class="seg-tabs">
        <button class="seg-btn ${state.drawerTab === "perf" ? "active" : ""}" data-dt="perf">逐输入性能曲线 (${fn.benchmarks.rows.length})</button>
        <button class="seg-btn ${state.drawerTab === "code" ? "active" : ""}" data-dt="code">双架构源码对照</button>
        <button class="seg-btn ${state.drawerTab === "verify" ? "active" : ""}" data-dt="verify">验证凭证与上游溯源</button>
      </div>
    </div>
    ${tabHtml}
  `;

  document.getElementById("drawer-close").addEventListener("click", closeDrawer);
  content.querySelectorAll("[data-dt]").forEach((b) =>
    b.addEventListener("click", () => {
      state.drawerTab = b.getAttribute("data-dt");
      renderDrawer();
    })
  );
  content.querySelectorAll("[data-cs]").forEach((b) =>
    b.addEventListener("click", () => {
      if (b.getAttribute("data-cs") === "left") state.drawerLeft = b.getAttribute("data-ck");
      else state.drawerRight = b.getAttribute("data-ck");
      renderDrawer();
    })
  );
  content.querySelectorAll("[data-copy]").forEach((b) => b.addEventListener("click", () => copyText(b.getAttribute("data-copy"), b)));
  content.querySelectorAll("[data-copy-side]").forEach((b) =>
    b.addEventListener("click", () => {
      const k = b.getAttribute("data-copy-side") === "left" ? state.drawerLeft : state.drawerRight;
      copyText(fn.code[k]?.data?.text || "", b);
    })
  );
  bindTooltips(content);
}

/* ======================== Bootstrap ======================== */
initGlobalControls();
renderMainPage().catch((err) => {
  document.getElementById("app-root").innerHTML = `<div class="stage-card" style="margin-top:40px;color:var(--coral)"><strong>加载失败：</strong>${esc(err.message)}</div>`;
});
