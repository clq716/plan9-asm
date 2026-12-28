// Zero-dependency interactive & animated SVG visualizations for plan9-asm

const tipEl = () => document.getElementById("chart-tooltip");

export function bindTooltips(container) {
  const tip = tipEl();
  if (!tip) return;
  container.querySelectorAll("[data-tip]").forEach((el) => {
    el.addEventListener("mouseenter", (e) => {
      tip.innerHTML = el.getAttribute("data-tip");
      tip.classList.remove("hidden");
      positionTip(e, tip);
    });
    el.addEventListener("mousemove", (e) => positionTip(e, tip));
    el.addEventListener("mouseleave", () => tip.classList.add("hidden"));
  });
}

function positionTip(e, tip) {
  const pad = 14;
  let x = e.clientX + pad;
  let y = e.clientY + pad;
  const r = tip.getBoundingClientRect();
  if (x + r.width > window.innerWidth - 10) x = e.clientX - r.width - pad;
  if (y + r.height > window.innerHeight - 10) y = e.clientY - r.height - pad;
  tip.style.left = `${Math.max(8, x)}px`;
  tip.style.top = `${Math.max(8, y)}px`;
}

function esc(s) {
  return String(s ?? "")
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}

/**
 * 1. Animated Flow Sankey: Archive (3,145) -> Filtered (1,189) -> General vs Crypto -> ARM64 Disposition
 */
export function renderAnimatedSankeySVG(totals) {
  const W = 860;
  const H = 278;
  const colX = [12, 224, 444, 666];
  const nodeW = 14;

  const cols = [
    [{ id: "raw", label: "初筛归档", val: totals.archive_variants, color: "#64748b", y: 28, h: 224 }],
    [
      { id: "active", label: "Linux 有效语料", val: totals.implementations, color: "#0f766e", y: 28, h: 102 },
      { id: "merged", label: "等价去重合并", val: totals.merged_variants, color: "#94a3b8", y: 140, h: 42 },
      { id: "excl", label: "排除非目标", val: totals.excluded_non_crypto, color: "#cbd5e1", y: 192, h: 60 },
    ],
    [
      { id: "gen", label: "corpus/ 通用核心区", val: totals.general_implementations, color: "#0f766e", y: 28, h: 128 },
      { id: "cry", label: "crypto/ 密码学隔离区", val: totals.crypto_implementations, color: "#d95d39", y: 172, h: 72 },
    ],
    [
      { id: "ported", label: "移植 (ported)", val: totals.status.ported, color: "#0f766e", y: 28, h: 98 },
      { id: "opt", label: "超官方优化", val: totals.status.optimized, color: "#0369a1", y: 135, h: 48 },
      { id: "ret", label: "理性保留官方", val: totals.status.retained, color: "#64748b", y: 191, h: 35 },
      { id: "unp", label: "x86 专有不移植", val: totals.status.unported, color: "#d95d39", y: 234, h: 20 },
    ],
  ];

  const map = {};
  cols.forEach((col, ci) =>
    col.forEach((n) => {
      n.x = colX[ci];
      n.outOff = 0;
      n.inOff = 0;
      map[n.id] = n;
    })
  );

  const links = [
    ["raw", "active", totals.implementations, "#0f766e", true, "清洗验证保留 1,189 个 Linux 有效实现"],
    ["raw", "merged", totals.merged_variants, "#94a3b8", false, "字节相同及汇编输出等价去重合并 501 项"],
    ["raw", "excl", totals.excluded_non_crypto, "#cbd5e1", false, "排除纯跳转 (839)、非 Linux 平台与特权桩等 1,455 项"],
    ["active", "gen", totals.general_implementations, "#0f766e", true, "corpus/ 通用核心区：815 实现（105 项目），高价值且完整沉淀进 Skill"],
    ["active", "cry", totals.crypto_implementations, "#d95d39", true, "crypto/corpus/ 密码学区：374 实现（51 项目），受安全策略约束待后续专项补齐"],
    ["gen", "ported", totals.status_general.ported, "#0f766e", true, "通用移植：424 实现 / 359 目录（920B 相对纯 Go 中位 2.85×）"],
    ["gen", "opt", totals.status_general.optimized, "#0369a1", true, "通用超官方优化：186 实现 / 154 目录（相对官方 ARM64 中位 1.48×）"],
    ["gen", "ret", totals.status_general.retained, "#64748b", false, "通用保留官方：161 实现（代码审查 113 + 实测未超 5% 48）"],
    ["gen", "unp", totals.status_general.unported, "#d95d39", false, "通用 x86 专有不移植：44 实现（CPUID/XGETBV/MXCSR/段寄存器等）"],
    ["cry", "ported", totals.status_crypto.ported, "#d95d39", false, "密码学移植：229 实现 / 214 目录（当前优化程度较低，待后续补齐）"],
    ["cry", "opt", totals.status_crypto.optimized, "#e07a5f", false, "密码学优化：96 实现 / 96 目录（中位 1.19×，待后续深化）"],
    ["cry", "ret", totals.status_crypto.retained, "#94a3b8", false, "密码学保留官方：41 实现"],
    ["cry", "unp", totals.status_crypto.unported, "#f4a261", false, "密码学 x86 专有不移植：8 实现"],
  ];

  const outSum = {};
  const inSum = {};
  links.forEach(([s, t, v]) => {
    outSum[s] = (outSum[s] || 0) + v;
    inSum[t] = (inSum[t] || 0) + v;
  });

  const basePaths = [];
  const particlePaths = [];
  links.forEach(([sId, tId, val, color, animate, tip]) => {
    const s = map[sId];
    const t = map[tId];
    const sh = Math.max(2, (val / (outSum[sId] || 1)) * s.h);
    const th = Math.max(2, (val / (inSum[tId] || 1)) * t.h);
    const y0 = s.y + s.outOff + sh / 2;
    const y1 = t.y + t.inOff + th / 2;
    s.outOff += sh;
    t.inOff += th;
    const x0 = s.x + nodeW;
    const x1 = t.x;
    const mx = (x0 + x1) / 2;
    const d = `M${x0},${y0.toFixed(1)} C${mx},${y0.toFixed(1)} ${mx},${y1.toFixed(1)} ${x1},${y1.toFixed(1)}`;
    const sw = Math.max(2, (sh + th) / 2);
    basePaths.push(
      `<path d="${d}" fill="none" stroke="${color}" stroke-opacity="0.24" stroke-width="${sw.toFixed(1)}" data-tip="${esc(tip)}" style="cursor:pointer;transition:stroke-opacity .16s" onmouseenter="this.setAttribute('stroke-opacity','0.58')" onmouseleave="this.setAttribute('stroke-opacity','0.24')"/>`
    );
    if (animate) {
      particlePaths.push(
        `<path d="${d}" fill="none" stroke="${color}" stroke-opacity="0.72" stroke-width="2" stroke-linecap="round" class="flow-particle" pointer-events="none"/>`
      );
    }
  });

  const nodes = [];
  cols.forEach((col) =>
    col.forEach((n) => {
      const lx = n.x + nodeW + 8;
      const ly = n.y + Math.min(15, n.h / 2 + 4);
      nodes.push(`
        <g data-tip="<strong>${esc(n.label)}</strong><br/>数量：${n.val.toLocaleString()}">
          <rect x="${n.x}" y="${n.y}" width="${nodeW}" height="${n.h}" rx="3" fill="${n.color}"/>
          <text x="${lx}" y="${ly}" fill="var(--ink)" font-size="11.5" font-weight="650">${esc(n.label)}</text>
          <text x="${lx}" y="${ly + 14}" fill="var(--ink-muted)" font-size="11" font-family="var(--font-mono)">${n.val.toLocaleString()}</text>
        </g>`);
    })
  );

  const heads = [
    [12, "① 原始归档"],
    [224, "② 清洗去重"],
    [444, "③ 分区定位"],
    [666, "④ ARM64 处置"],
  ].map(([x, txt]) => `<text x="${x}" y="14" fill="var(--ink-subtle)" font-size="11" font-weight="700">${txt}</text>`);

  return `<svg viewBox="0 0 ${W} ${H}" width="${W}" height="${H}">${heads.join("")}${basePaths.join("")}${particlePaths.join("")}${nodes.join("")}</svg>`;
}

/**
 * 2. Animated 3-Route Skill Precipitation Architecture SVG (C-centric convergence)
 * routeIdx: 0 = Generic Multi-Tier C Kernels, 1 = Whole-Function Translated C + Peephole, 2 = Playbook Model C + Guards
 */
export function renderSkillRouteSVG(routeIdx) {
  const W = 860;
  const H = 228;
  const activeColor = routeIdx === 2 ? "#fb8159" : "#2dd4bf";

  const routes = [
    {
      y: 44,
      midLabel: "路径 1：通用多档位 C 内核 + 签名视图",
      midSub: "224 通用内核 · 379 档位 · 10 声明视图",
      endLabel: "920B 保护页对拍选档 → c2plan9",
      endSub: "独立子进程试跑 (强制内联编译)",
    },
    {
      y: 114,
      midLabel: "路径 2：整函数直译 C + 数据流窥孔",
      midSub: "181 向量行 · 62 窥孔 (76.5% 覆盖)",
      endLabel: "免算法识别直译 → SSE/AVX2 择优",
      endSub: "数据流窥孔 + 循环改写 → c2plan9",
    },
    {
      y: 184,
      midLabel: "路径 3：Playbook 补写 C + 探测门禁",
      midSub: "9 篇指南 · 11 原语 · 17 验证模板",
      endLabel: "参考预检 + 模型写 C（严禁手改 .s）",
      endSub: "仅 AVX-512 / 复杂状态机 · 12 步交付",
    },
  ];

  const srcBox = `
    <rect x="12" y="58" width="172" height="112" rx="10" fill="#151e2e" stroke="#2dd4bf" stroke-width="1.6"/>
    <text x="98" y="88" text-anchor="middle" fill="#2dd4bf" font-size="10.5" font-family="var(--font-mono)" font-weight="700">C 中间语言架构</text>
    <text x="98" y="112" text-anchor="middle" fill="#f8fafc" font-size="13.5" font-weight="700">corpus/ 通用语料抽象</text>
    <text x="98" y="132" text-anchor="middle" fill="#94a3b8" font-size="11">满足 5 项准入红线离线沉淀</text>
    <text x="98" y="150" text-anchor="middle" fill="#fb8159" font-size="10.5">淘汰单项目特化汇编库</text>
  `;

  const lines = [];
  const boxes = [];

  routes.forEach((r, idx) => {
    const isAct = idx === routeIdx;
    const stroke = isAct ? activeColor : "#334155";
    const op = isAct ? 1 : 0.35;
    const d1 = `M184,114 C232,114 236,${r.y} 284,${r.y}`;
    const d2 = `M544,${r.y} L602,${r.y}`;

    lines.push(`<path d="${d1}" fill="none" stroke="${stroke}" stroke-width="${isAct ? 2.5 : 1.5}" stroke-opacity="${op}"/>`);
    lines.push(`<path d="${d2}" fill="none" stroke="${stroke}" stroke-width="${isAct ? 2.5 : 1.5}" stroke-opacity="${op}"/>`);
    if (isAct) {
      lines.push(`<path d="${d1}" fill="none" stroke="#ffffff" stroke-width="2" class="flow-particle"/>`);
      lines.push(`<path d="${d2}" fill="none" stroke="#ffffff" stroke-width="2" class="flow-particle"/>`);
    }

    boxes.push(`
      <g style="cursor:pointer" data-skill-route="${idx}">
        <rect x="284" y="${r.y - 24}" width="260" height="48" rx="8" fill="${isAct ? "#18293b" : "#111827"}" stroke="${stroke}" stroke-width="${isAct ? 2 : 1}" opacity="${isAct ? 1 : 0.65}"/>
        <text x="296" y="${r.y - 4}" fill="${isAct ? "#f8fafc" : "#94a3b8"}" font-size="12" font-weight="700">${esc(r.midLabel)}</text>
        <text x="296" y="${r.y + 13}" fill="${isAct ? activeColor : "#64748b"}" font-size="10.5" font-family="var(--font-mono)">${esc(r.midSub)}</text>

        <rect x="602" y="${r.y - 24}" width="246" height="48" rx="8" fill="${isAct ? "#18293b" : "#111827"}" stroke="${stroke}" stroke-width="${isAct ? 2 : 1}" opacity="${isAct ? 1 : 0.65}"/>
        <text x="614" y="${r.y - 4}" fill="${isAct ? "#f8fafc" : "#94a3b8"}" font-size="12" font-weight="700">${esc(r.endLabel)}</text>
        <text x="614" y="${r.y + 13}" fill="${isAct ? "#cbd5e1" : "#64748b"}" font-size="10.5" font-family="var(--font-mono)">${esc(r.endSub)}</text>
      </g>
    `);
  });

  return `<svg viewBox="0 0 ${W} ${H}" width="${W}" height="${H}">${lines.join("")}${srcBox}${boxes.join("")}</svg>`;
}

/**
 * 3. Domain Horizontal Dumbbell Chart
 */
export function renderDomainBenchSVG(domains, color = "#0f766e") {
  const valid = domains.filter((d) => d.med_of_meds != null);
  if (!valid.length) return "";
  const rowH = 34;
  const W = 820;
  const H = 34 + valid.length * rowH + 22;
  const padL = 232;
  const padR = 82;
  const pw = W - padL - padR;

  const maxV = Math.max(3, ...valid.map((d) => d.med_of_maxs || d.med_of_meds || 1)) * 1.12;
  const sx = (v) => padL + (v / maxV) * pw;
  const x1 = sx(1.0);

  const ticks = [1, 2, 4, 6, 8].filter((t) => t <= maxV);
  const grid = ticks.map(
    (t) => `
    <line x1="${sx(t)}" y1="22" x2="${sx(t)}" y2="${H - 20}" stroke="var(--rule)" stroke-dasharray="${t === 1 ? "none" : "3 3"}"/>
    <text x="${sx(t)}" y="${H - 5}" text-anchor="middle" fill="var(--ink-muted)" font-size="11" font-family="var(--font-mono)">${t}×</text>`
  );

  const rows = valid.map((d, idx) => {
    const y = 36 + idx * rowH;
    const xm = sx(d.med_of_meds);
    const xMax = sx(d.med_of_maxs || d.med_of_meds);
    const tip = `<strong>${esc(d.domain)}</strong><br/>实测目录：${d.measured_dirs}/${d.dirs}<br/>中位加速：<b>${d.med_of_meds}×</b> · 最好输入中位：<b>${d.med_of_maxs}×</b>`;
    return `<g data-tip="${esc(tip)}">
      <text x="${padL - 10}" y="${y + 4}" text-anchor="end" fill="var(--ink-2)" font-size="12" font-weight="550">${esc(d.domain)} (${d.measured_dirs})</text>
      <line x1="${x1}" y1="${y}" x2="${xMax}" y2="${y}" stroke="${color}" stroke-opacity="0.28" stroke-width="7" stroke-linecap="round"/>
      <line x1="${x1}" y1="${y}" x2="${xm}" y2="${y}" stroke="${color}" stroke-width="7" stroke-linecap="round"/>
      <circle cx="${xm}" cy="${y}" r="4.5" fill="${color}" stroke="var(--surface)" stroke-width="1.5"/>
      <circle cx="${xMax}" cy="${y}" r="3.5" fill="var(--surface)" stroke="${color}" stroke-width="2"/>
      <text x="${W - 8}" y="${y + 4}" text-anchor="end" fill="var(--ink)" font-size="11.5" font-family="var(--font-mono)" font-weight="700">${d.med_of_meds}× / ${d.med_of_maxs}×</text>
    </g>`;
  });

  return `<svg viewBox="0 0 ${W} ${H}" width="${W}" height="${H}">
    <text x="${padL}" y="13" fill="var(--ink-muted)" font-size="11">实心条：各输入中位加速 · 延伸至空心点：最好输入中位数</text>
    <text x="${W - 8}" y="13" text-anchor="end" fill="var(--ink-muted)" font-size="11">中位 / 峰值</text>
    ${grid.join("")}${rows.join("")}
  </svg>`;
}

/**
 * 4. Trade-off Scatter Plot (inside Workbench)
 */
export function renderScatterSVG(items) {
  const pts = items.filter((d) => d.max_x != null && d.min_x != null && d.max_x > 0 && d.min_x > 0);
  if (!pts.length) {
    return `<div style="padding:36px;text-align:center;color:var(--ink-muted)">当前筛选条件下无带实测加速比的函数</div>`;
  }
  const W = 900;
  const H = 350;
  const pad = { t: 24, r: 28, b: 44, l: 58 };
  const pw = W - pad.l - pad.r;
  const ph = H - pad.t - pad.b;

  const minX = 0.2;
  const maxX = Math.max(32, ...pts.map((p) => p.max_x)) * 1.15;
  const minY = 0.1;
  const maxY = Math.max(12, ...pts.map((p) => p.min_x)) * 1.2;

  const sx = (v) => pad.l + ((Math.log10(Math.max(minX, v)) - Math.log10(minX)) / (Math.log10(maxX) - Math.log10(minX))) * pw;
  const sy = (v) => pad.t + ph - ((Math.log10(Math.max(minY, v)) - Math.log10(minY)) / (Math.log10(maxY) - Math.log10(minY))) * ph;

  const xTicks = [0.25, 0.5, 1, 2, 5, 10, 25].filter((t) => t >= minX && t <= maxX);
  const yTicks = [0.2, 0.5, 1, 2, 5, 10].filter((t) => t >= minY && t <= maxY);

  const gridX = xTicks.map((t) => {
    const x = sx(t);
    return `<line x1="${x}" y1="${pad.t}" x2="${x}" y2="${pad.t + ph}" stroke="var(--rule)" stroke-dasharray="${t === 1 ? "none" : "3 3"}"/>
            <text x="${x}" y="${pad.t + ph + 18}" text-anchor="middle" fill="var(--ink-muted)" font-size="11" font-family="var(--font-mono)">${t}×</text>`;
  });
  const gridY = yTicks.map((t) => {
    const y = sy(t);
    return `<line x1="${pad.l}" y1="${y}" x2="${pad.l + pw}" y2="${y}" stroke="var(--rule)" stroke-dasharray="${t === 1 ? "none" : "3 3"}"/>
            <text x="${pad.l - 8}" y="${y + 4}" text-anchor="end" fill="var(--ink-muted)" font-size="11" font-family="var(--font-mono)">${t}×</text>`;
  });

  const refX = sx(1.05);
  const refY = sy(0.95);
  const quads = `
    <rect x="${refX}" y="${pad.t}" width="${pad.l + pw - refX}" height="${refY - pad.t}" fill="#0f766e" fill-opacity="0.06"/>
    <rect x="${refX}" y="${refY}" width="${pad.l + pw - refX}" height="${pad.t + ph - refY}" fill="#d95d39" fill-opacity="0.06"/>
    <line x1="${refX}" y1="${pad.t}" x2="${refX}" y2="${pad.t + ph}" stroke="#0f766e" stroke-dasharray="4 3" stroke-opacity="0.65"/>
    <line x1="${pad.l}" y1="${refY}" x2="${pad.l + pw}" y2="${refY}" stroke="#d95d39" stroke-dasharray="4 3" stroke-opacity="0.7"/>
    <text x="${refX + 10}" y="${pad.t + 17}" fill="var(--teal)" font-size="11.5" font-weight="650">全输入稳赚区 (最高&gt;1.05× 且 最低≥0.95×)</text>
    <text x="${pad.l + pw - 8}" y="${pad.t + ph - 8}" text-anchor="end" fill="var(--coral)" font-size="11.5" font-weight="650">长输入高收益 / 短输入权衡区 (&lt;0.95×)</text>
  `;

  const circles = pts.map((p) => {
    const fill = p.status === "optimized" ? "#0369a1" : "#0f766e";
    const tip = `<strong>${esc(p.fn)}</strong><br/>项目：${esc(p.projects[0])}<br/>最高 <b>${p.max_x}×</b> · 中位 <b>${p.med_x}×</b> · 最低 <b>${p.min_x}×</b>`;
    return `<circle cx="${sx(p.max_x).toFixed(1)}" cy="${sy(p.min_x).toFixed(1)}" r="4.2" fill="${fill}" fill-opacity="0.74" stroke="var(--surface)" stroke-width="1" style="cursor:pointer" data-open-fn="${esc(p.id)}" data-tip="${esc(tip)}"/>`;
  });

  return `<svg viewBox="0 0 ${W} ${H}" width="${W}" height="${H}">
    ${quads}${gridX.join("")}${gridY.join("")}${circles.join("")}
    <text x="${pad.l + pw / 2}" y="${H - 6}" text-anchor="middle" fill="var(--ink-muted)" font-size="11.5">最高加速倍数（对数坐标）</text>
    <text x="15" y="${pad.t + ph / 2}" text-anchor="middle" fill="var(--ink-muted)" font-size="11.5" transform="rotate(-90 15 ${pad.t + ph / 2})">最低加速倍数</text>
  </svg>`;
}

/**
 * 5. Per-Input Dual Scaling Chart inside Function Detail Drawer
 */
export function renderInputScalingSVG(rows, baselineLabel) {
  const valid = rows.filter((r) => r.new_ns != null);
  if (!valid.length) return `<p style="color:var(--ink-muted)">该目录无逐输入测速记录。</p>`;

  const W = 860;
  const H = 252;
  const pad = { t: 24, r: 44, b: 62, l: 58 };
  const pw = W - pad.l - pad.r;
  const ph = H - pad.t - pad.b;

  const hasRatio = valid.some((r) => r.ratio != null);
  const maxRatio = hasRatio ? Math.max(1.5, ...valid.map((r) => r.ratio || 0)) * 1.15 : 2;
  const maxNs = Math.max(1, ...valid.map((r) => Math.max(r.new_ns || 0, r.base_ns || 0))) * 1.12;

  const n = valid.length;
  const step = pw / Math.max(1, n);
  const barW = Math.min(22, Math.max(5, step * 0.34));

  const yNs = (v) => pad.t + ph - (v / maxNs) * ph;
  const yRat = (v) => pad.t + ph - (v / maxRatio) * ph;

  const grid = [0, 0.25, 0.5, 0.75, 1].map((f) => {
    const y = pad.t + ph - f * ph;
    const nsLbl = (maxNs * f).toFixed(maxNs >= 100 ? 0 : 1);
    const ratLbl = (maxRatio * f).toFixed(1);
    return `<line x1="${pad.l}" y1="${y}" x2="${pad.l + pw}" y2="${y}" stroke="var(--rule)" stroke-dasharray="3 3"/>
      <text x="${pad.l - 7}" y="${y + 4}" text-anchor="end" fill="var(--ink-muted)" font-size="10.5" font-family="var(--font-mono)">${nsLbl}</text>
      ${hasRatio ? `<text x="${pad.l + pw + 7}" y="${y + 4}" fill="var(--teal)" font-size="10.5" font-family="var(--font-mono)">${ratLbl}×</text>` : ""}`;
  });

  const line1x = hasRatio && maxRatio > 1 ? `<line x1="${pad.l}" y1="${yRat(1)}" x2="${pad.l + pw}" y2="${yRat(1)}" stroke="#d95d39" stroke-dasharray="4 3" stroke-width="1.3"/>` : "";

  const bars = [];
  const linePts = [];
  const dots = [];
  const xLabels = [];
  const labelStride = Math.max(1, Math.ceil(n / 12));

  valid.forEach((r, i) => {
    const cx = pad.l + i * step + step / 2;
    const tip = `<strong>输入：${esc(r.input)}</strong><br/>
      ${r.base_ns != null ? `${esc(baselineLabel)}：<b>${r.base_ns} ns</b><br/>` : ""}
      本目录 ARM64：<b>${r.new_ns} ns</b>
      ${r.ratio != null ? `<br/>加速倍数：<b>${r.ratio}×</b>` : ""}`;

    if (r.base_ns != null) {
      const hB = Math.max(1, pad.t + ph - yNs(r.base_ns));
      bars.push(`<rect x="${(cx - barW - 1).toFixed(1)}" y="${yNs(r.base_ns).toFixed(1)}" width="${barW.toFixed(1)}" height="${hB.toFixed(1)}" rx="2" fill="#94a3b8" fill-opacity="0.65" data-tip="${esc(tip)}"/>`);
    }
    const hN = Math.max(1, pad.t + ph - yNs(r.new_ns));
    bars.push(`<rect x="${(cx + 1).toFixed(1)}" y="${yNs(r.new_ns).toFixed(1)}" width="${barW.toFixed(1)}" height="${hN.toFixed(1)}" rx="2" fill="#0f766e" data-tip="${esc(tip)}"/>`);

    if (hasRatio && r.ratio != null) {
      const py = yRat(r.ratio);
      linePts.push(`${cx.toFixed(1)},${py.toFixed(1)}`);
      dots.push(`<circle cx="${cx.toFixed(1)}" cy="${py.toFixed(1)}" r="4" fill="${r.ratio < 0.95 ? "#d95d39" : "#0369a1"}" stroke="var(--surface)" stroke-width="1.4" data-tip="${esc(tip)}"/>`);
    }
    if (i % labelStride === 0 || i === n - 1) {
      const shortLbl = r.input.length > 14 ? r.input.slice(0, 13) + "…" : r.input;
      xLabels.push(`<text x="${cx.toFixed(1)}" y="${pad.t + ph + 14}" text-anchor="end" fill="var(--ink-muted)" font-size="10.5" font-family="var(--font-mono)" transform="rotate(-28 ${cx.toFixed(1)} ${pad.t + ph + 14})">${esc(shortLbl)}</text>`);
    }
  });

  const polyline = linePts.length > 1 ? `<polyline points="${linePts.join(" ")}" fill="none" stroke="#0369a1" stroke-width="2" stroke-linejoin="round"/>` : "";

  const legend = `
    <g transform="translate(${pad.l}, 11)">
      <rect x="0" y="-7" width="10" height="10" rx="2" fill="#94a3b8" fill-opacity="0.7"/>
      <text x="14" y="2" fill="var(--ink-muted)" font-size="11">${esc(baselineLabel)} (ns)</text>
      <rect x="155" y="-7" width="10" height="10" rx="2" fill="#0f766e"/>
      <text x="169" y="2" fill="var(--ink-muted)" font-size="11">本目录 ARM64 (ns)</text>
      ${hasRatio ? `<circle cx="320" cy="-2" r="4" fill="#0369a1"/><text x="329" y="2" fill="var(--ink-muted)" font-size="11">加速倍数（右轴，红虚线=1.0×）</text>` : ""}
    </g>`;

  return `<svg viewBox="0 0 ${W} ${H}" width="${W}" height="${H}">${legend}${grid.join("")}${line1x}${bars.join("")}${polyline}${dots.join("")}${xLabels.join("")}</svg>`;
}
