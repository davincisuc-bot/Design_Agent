// 자기 자신을 뺀 DB에서 원래 사조를 다시 찾는지 확인한다.  node scripts/eval_translator.js
const fs = require('fs'), p = require('path').join(__dirname, '../app/translator/'); require(p + 'match.js');
const docs = JSON.parse(fs.readFileSync(p + 'docs.json')), ix = Match.build(docs), T = docs.filter(d => d.k !== 'movement' && d.mv.length), P = {};
let a = 0, b = 0;
for (const d of T) {
  // 실제 이미지처럼 정보가 적은 상황: 묘사 절반, 분위기 4개만 쓴다
  const r = Match.search(ix, { traits: d.t.filter((_, i) => i % 2 == 0), moods: d.m.slice(0, 4), colors: d.c.map(h => ({ h })) }, { skip: d.id }).movements.slice(0, 5).map(x => x.n);
  if (d.mv.includes(r[0])) a++; if (r.some(x => d.mv.includes(x))) b++;
  for (const m of d.mv) { const q = P[m] = P[m] || [0, 0]; q[1]++; if (r.includes(m)) q[0]++; }
}
const e = Object.entries(P).sort((x, y) => x[1][0] / x[1][1] - y[1][0] / y[1][1]), f = x => (x * 100).toFixed(0) + '%';
console.log(`대상 ${T.length}건  1위 적중 ${f(a / T.length)}  5위 안 ${f(b / T.length)}  사조별 평균(5위 안) ${f(e.reduce((s, [, q]) => s + q[0] / q[1], 0) / e.length)}`);
console.log('약한 사조:', e.filter(([, q]) => q[0] / q[1] < .4).map(([n, q]) => `${n} ${q.join('/')}`).join(', '));
