// 고른 단어·묘사·색으로 DB에서 가까운 사조와 작가·주제를 찾는다. AI를 쓰지 않는다.
(function (g) {
  const norm = s => String(s).toLowerCase().replace(/[^가-힣a-z0-9]/g, '');
  const grams = l => { const o = new Map(); for (const p of l) { const s = norm(p); for (let i = 0; i < s.length - 1; i++) { const k = s.slice(i, i + 2); o.set(k, (o.get(k) || 0) + 1); } } return o; };
  function lab(h) {
    const c = [1, 3, 5].map(i => parseInt(h.slice(i, i + 2), 16) / 255).map(v => v > .04045 ? ((v + .055) / 1.055) ** 2.4 : v / 12.92);
    const f = t => t > .008856 ? Math.cbrt(t) : 7.787 * t + 16 / 116;
    const x = f((c[0] * .4124 + c[1] * .3576 + c[2] * .1805) / .95047), y = f(c[0] * .2126 + c[1] * .7152 + c[2] * .0722), z = f((c[0] * .0193 + c[1] * .1192 + c[2] * .9505) / 1.08883);
    return [116 * y - 16, 500 * (x - y), 200 * (y - z)];
  }
  const dist = (a, b) => Math.hypot(a[0] - b[0], a[1] - b[1], a[2] - b[2]);
  function build(docs) {
    const df = new Map(), md = new Map(), N = docs.length;
    const D = docs.map(d => { const v = grams([...d.t, ...d.m]); for (const k of v.keys()) df.set(k, (df.get(k) || 0) + 1); for (const m of new Set(d.m)) md.set(m, (md.get(m) || 0) + 1); return { d, v, l: d.c.map(lab) }; });
    const vec = v => { let n = 0; const o = new Map(); for (const [k, c] of v) { const w = (1 + Math.log(c)) * Math.log(1 + N / (df.get(k) || N)); o.set(k, w); n += w * w; } n = Math.sqrt(n) || 1; for (const k of o.keys()) o.set(k, o.get(k) / n); return o; };
    for (const e of D) e.v = vec(e.v);
    return { D, md, N, vec };
  }
  // q = {traits:[묘사], moods:[분위기 단어], colors:[{h,share}]}
  function search(ix, q, opt = {}) {
    const W = Object.assign({ t: 1, m: .25, c: .1 }, opt.w), qv = ix.vec(grams([...q.traits, ...q.moods]));
    const ql = (q.colors || []).map(c => [lab(c.h), c.share || 1]), qs = ql.reduce((a, c) => a + c[1], 0) || 1, idf = m => Math.log(1 + ix.N / (ix.md.get(m) || ix.N)), qm = q.moods.reduce((a, m) => a + idf(m), 0) || 1;
    const R = ix.D.filter(e => e.d.id !== opt.skip).map(e => {
      let t = 0; for (const [k, w] of qv) t += w * (e.v.get(k) || 0);
      const mm = q.moods.filter(m => e.d.m.includes(m)), m = mm.reduce((a, x) => a + idf(x), 0) / qm;
      const c = e.l.length && ql.length ? ql.reduce((a, [l, s]) => a + s * Math.max(0, 1 - Math.min(...e.l.map(x => dist(l, x))) / 45), 0) / qs : 0;
      return { d: e.d, t, m, c, moods: mm, s: W.t * t + W.m * m + W.c * c };
    }).sort((a, b) => b.s - a.s);
    // 사조 점수: 그 사조의 작가·주제 중 가까운 3개 + 사조 자체를 설명한 문서. 자료가 적은 사조도 나오도록 보정한 값(scripts/eval_translator.js로 잰다)
    const M = new Map(), O = new Map();
    for (const r of R) for (const v of r.d.mv) if (r.d.k === 'movement') O.set(v, r); else { const a = M.get(v) || []; if (a.length < 3) a.push(r); M.set(v, a); }
    const movements = [...O].map(([n, o]) => { const a = M.get(n) || [], s = i => (a[i] || a[i - 1] || a[0] || { s: 0 }).s; return { n, o, by: a, s: s(0) * .5 + s(1) * .3 + s(2) * .2 + o.s * .5 }; }).sort((a, b) => b.s - a.s);
    return { docs: R, movements };
  }
  // 묘사 하나와 가장 닮은 DB 묘사
  function near(d, traits) {
    const o = []; for (const x of d.t) { const a = grams([x]); for (const y of traits) { const b = grams([y]); let n = 0; for (const k of a.keys()) if (b.has(k)) n++; const s = 2 * n / ((a.size + b.size) || 1); if (s >= .4) o.push([x, s]); } }
    return [...new Map(o.sort((a, b) => b[1] - a[1])).keys()].slice(0, 3);
  }
  g.Match = { build, search, near, lab, dist };
})(typeof window === 'undefined' ? globalThis : window);
