/**
 * Design Agent nightly collector (Google Apps Script, bound to the Design Agent DB sheet).
 *
 * Every night it:
 *   1. pulls public-domain images from the Art Institute of Chicago and The Met
 *      (posters, paintings, photographs, fashion, crafts, interiors, architecture ...),
 *   2. asks Gemini to generate original design-reference images,
 *   3. asks Gemini for candidate words for every waiting image,
 * and writes everything to the images tab so the phone card page only has to show it.
 *
 * Setup: Project Settings > Script properties > GEMINI_API_KEY (free project key) and,
 * optionally, GEMINI_API_KEY_PAID (key from a project with billing, used only when the
 * free key hits its quota). Then run setup() once.
 */
const CFG = {
  FOLDER_ID: '1eT1akdN2xCFGcygxRdpQkhi31KKvtvO1', // Drive "images" folder
  MUSEUM_PER_NIGHT: 40,
  GENERATE_PER_NIGHT: 10,
  CLAUDE_SHARE: 0.15,          // share of images left for Claude to suggest words (to compare quality)
  TEXT_MODEL: 'gemini-3.5-flash',
  IMAGE_MODEL: 'gemini-3.1-flash-image',
  RUN_HOURS: [1, 2, 3, 4, 5],  // Asia/Seoul
  MAX_MS: 5 * 60 * 1000,       // Apps Script stops a run at 6 minutes
};

const QUERIES = [ // [field, source, query]
  ['그래픽·포스터', 'aic', 'poster'], ['그래픽·포스터', 'met', 'lithograph poster'],
  ['타이포', 'aic', 'alphabet lettering'], ['로고', 'met', 'monogram design'],
  ['제품', 'met', 'chair'], ['제품', 'aic', 'lamp design'], ['패키지', 'met', 'box label'],
  ['공간·인테리어', 'aic', 'thorne miniature room'], ['공간·인테리어', 'met', 'period room'],
  ['건축', 'aic', 'architectural drawing'],
  ['명화', 'aic', 'oil painting'], ['명화', 'met', 'oil on canvas'], ['명화', 'aic', 'impressionism'],
  ['사진', 'aic', 'photograph'], ['사진', 'met', 'gelatin silver print'],
  ['패션', 'met', 'evening dress'], ['패션', 'met', 'fashion plate'], ['패션', 'aic', 'textile pattern'],
  ['일러스트', 'aic', 'illustration'], ['일러스트', 'met', 'woodblock print'],
  ['공예', 'met', 'ceramic vase'], ['공예', 'aic', 'glass vessel'],
];
const FIELD_EN = {
  '로고': 'logo mark', '그래픽·포스터': 'graphic poster', '타이포': 'typographic composition',
  '웹·UI': 'website landing page', '제품': 'product design object', '패키지': 'packaging design',
  '공간·인테리어': 'interior space', '건축': 'building architecture', '패션': 'fashion outfit',
  '일러스트': 'illustration', '공예': 'craft object', '사진': 'art photograph', '명화': 'painting',
};
const FIELDS = Object.keys(FIELD_EN);

// ---------- entry points ----------

function setup() {
  const ss = ss_();
  ss.getSheetByName('images').getRange('M1').setValue('word_source');
  ss.getSheetByName('picks').getRange('I1').setValue('word_source');
  const f = ss.getSheetByName('fields');
  const have = f.getRange('A2:A').getValues().flat().filter(String);
  FIELDS.filter(x => !have.includes(x)).forEach(x => f.appendRow([x, '']));
  ScriptApp.getProjectTriggers().filter(t => t.getHandlerFunction() === 'nightly').forEach(t => ScriptApp.deleteTrigger(t));
  CFG.RUN_HOURS.forEach(h => ScriptApp.newTrigger('nightly').timeBased().atHour(h).everyDays(1).inTimezone('Asia/Seoul').create());
  key_(); // fails early if the API key is missing
  Logger.log('ready: nightly runs at ' + CFG.RUN_HOURS.join(', ') + 'h');
}

function nightly() {
  const t0 = Date.now(), left = () => Date.now() - t0 < CFG.MAX_MS;
  const c = counts_();
  const seen = new Set(sheet_('images').getRange('G2:G').getValues().flat().filter(String));
  for (let tries = 0; c.museum < CFG.MUSEUM_PER_NIGHT && tries < 60 && left(); tries++) {
    try { if (museumOne_(seen)) c.museum++; } catch (e) { Logger.log('museum: ' + e); }
    saveCounts_(c);
  }
  for (let tries = 0; c.gen < CFG.GENERATE_PER_NIGHT && tries < 20 && left(); tries++) {
    try { if (generateOne_()) c.gen++; } catch (e) { Logger.log('generate: ' + e); }
    saveCounts_(c);
  }
  suggestPending_(left);
}

// ---------- museum images ----------

function museumOne_(seen) {
  const [field, src, q] = pick_(QUERIES);
  const items = src === 'aic' ? aic_(q) : met_(q);
  for (const it of items) {
    if (seen.has(it.source_url)) continue;
    const r = UrlFetchApp.fetch(it.img, { muteHttpExceptions: true });
    if (r.getResponseCode() !== 200) continue;
    seen.add(it.source_url);
    addImage_(r.getBlob(), field, '디자인 역사', it);
    return true;
  }
  return false;
}

function aic_(q) {
  const p = { q: q, 'query[term][is_public_domain]': 'true', limit: 10, page: 1 + Math.floor(Math.random() * 10),
    fields: 'id,title,artist_title,date_display,image_id' };
  const data = json_('https://api.artic.edu/api/v1/artworks/search?' + qs_(p)).data || [];
  return shuffle_(data).filter(a => a.image_id).map(a => ({
    title: a.title || '', maker: a.artist_title || '', year: a.date_display || '',
    license: 'CC0 (Art Institute of Chicago)', source_url: 'https://www.artic.edu/artworks/' + a.id,
    img: 'https://www.artic.edu/iiif/2/' + a.image_id + '/full/843,/0/default.jpg' }));
}

function met_(q) {
  const ids = json_('https://collectionapi.metmuseum.org/public/collection/v1.1/search?' +
    qs_({ q: q, hasImages: 'true', isPublicDomain: 'true' })).objectIDs || [];
  const out = [];
  for (const id of shuffle_(ids).slice(0, 6)) {
    try {
      const o = json_('https://collectionapi.metmuseum.org/public/collection/v1/objects/' + id);
      if (o.isPublicDomain && o.primaryImageSmall) out.push({ title: o.title || '', maker: o.artistDisplayName || '',
        year: o.objectDate || '', license: 'CC0 (The Met)', source_url: o.objectURL || '', img: o.primaryImageSmall });
    } catch (e) { /* skip object */ }
  }
  return out;
}

// ---------- Gemini ----------

function generateOne_() {
  const field = pick_(FIELDS);
  const styles = sheet_('styles').getRange('A2:F').getValues().filter(r => r[0]);
  const s = pick_(styles); // id, name_ko, name_en, era, region, mood
  const prompt = 'Create one original design reference image: a ' + FIELD_EN[field] + ' in the ' + s[2] +
    ' style, mood: ' + s[5] + '. Show the design itself, well lit, no captions, no watermarks, ' +
    'no real brand logos, no real people.';
  const res = gemini_(CFG.IMAGE_MODEL, [{ text: prompt }], { responseModalities: ['TEXT', 'IMAGE'] });
  const part = (res.candidates?.[0]?.content?.parts || []).find(p => p.inlineData);
  if (!part) return false;
  const blob = Utilities.newBlob(Utilities.base64Decode(part.inlineData.data), part.inlineData.mimeType, 'gen.png');
  addImage_(blob, field, '생성 이미지', { title: s[1] + ' × ' + field, maker: 'Gemini', year: today_(),
    license: 'AI 생성 (Gemini)', source_url: '' });
  return true;
}

function suggestPending_(left) {
  const sh = sheet_('images');
  const rows = sh.getRange(2, 1, Math.max(sh.getLastRow() - 1, 1), 13).getValues();
  const words = sheet_('words').getRange('A2:A').getValues().flat().filter(String);
  rows.forEach((r, k) => {
    if (!left() || !r[0] || r[9] || r[10] !== '대기' || r[12] !== 'gemini') return;
    try {
      const blob = DriveApp.getFileById(r[0]).getBlob();
      const prompt = '디자인 어휘 데이터를 모으고 있습니다. 첨부 이미지를 보고 아래 단어 목록에서 이 이미지를 설명할 가능성이 높은 단어 8개와, ' +
        '맞을 수도 아닐 수도 있어 경계를 시험할 단어 3개를 고르세요. 목록에 꼭 필요한 단어가 없으면 새 한국어 단어를 최대 2개 섞어도 됩니다. ' +
        '분야는 다음 중 하나로 고르세요: ' + FIELDS.join(', ') + '\n단어 목록: ' + words.join(', ') +
        '\nJSON으로만 답하세요: {"field":"...","words":["..."]}';
      const res = gemini_(CFG.TEXT_MODEL, [{ text: prompt },
        { inline_data: { mime_type: blob.getContentType(), data: Utilities.base64Encode(blob.getBytes()) } }],
        { responseMimeType: 'application/json' });
      const v = JSON.parse(res.candidates[0].content.parts[0].text);
      const w = (v.words || []).map(String).slice(0, 12);
      if (!w.length) return;
      sh.getRange(k + 2, 10).setValue('|' + w.join('|') + '|');
      if (!r[1] && FIELDS.includes(v.field)) sh.getRange(k + 2, 2).setValue(v.field);
    } catch (e) { Logger.log('suggest row ' + (k + 2) + ': ' + e); }
  });
}

function gemini_(model, parts, generationConfig) {
  // Free key first; on a quota error (429) fall back to the paid key, if one is set.
  const keys = [key_()].concat(PropertiesService.getScriptProperties().getProperty('GEMINI_API_KEY_PAID') || []);
  let last;
  for (const k of keys) {
    const r = UrlFetchApp.fetch('https://generativelanguage.googleapis.com/v1beta/models/' + model + ':generateContent', {
      method: 'post', contentType: 'application/json', muteHttpExceptions: true,
      headers: { 'x-goog-api-key': k },
      payload: JSON.stringify({ contents: [{ parts: parts }], generationConfig: generationConfig }) });
    const body = JSON.parse(r.getContentText());
    if (r.getResponseCode() === 200) return body;
    last = new Error(model + ' ' + r.getResponseCode() + ': ' + (body.error && body.error.message || ''));
    if (r.getResponseCode() !== 429) break;
  }
  throw last;
}

// ---------- helpers ----------

function addImage_(blob, field, sourceType, m) {
  const file = DriveApp.getFolderById(CFG.FOLDER_ID).createFile(blob.setName(today_() + '-' + Date.now() + '.' + (blob.getContentType() === 'image/png' ? 'png' : 'jpg')));
  const ws = Math.random() < CFG.CLAUDE_SHARE ? 'claude' : 'gemini';
  sheet_('images').appendRow([file.getId(), field, sourceType, m.title.slice(0, 120), m.maker.slice(0, 60), String(m.year).slice(0, 30),
    m.source_url, m.license, 'https://drive.google.com/file/d/' + file.getId() + '/view', '', '대기', today_(), ws]);
}
function counts_() {
  const v = JSON.parse(PropertiesService.getScriptProperties().getProperty('COUNTS') || '{}');
  return v.date === today_() ? v : { date: today_(), museum: 0, gen: 0 };
}
function saveCounts_(c) { PropertiesService.getScriptProperties().setProperty('COUNTS', JSON.stringify(c)); }
function key_() {
  const k = PropertiesService.getScriptProperties().getProperty('GEMINI_API_KEY');
  if (!k) throw new Error('Script property GEMINI_API_KEY is missing');
  return k;
}
const DB_ID = '1fQDuyoO_Alj4BxCIVGbNLJOWQeCVtY6Yfk0uRVlCGKs';
// Works whether the script is bound to the DB sheet or standalone at script.google.com.
function ss_() { return SpreadsheetApp.getActive() || SpreadsheetApp.openById(DB_ID); }
function sheet_(n) { return ss_().getSheetByName(n); }
function json_(u) { return JSON.parse(UrlFetchApp.fetch(u, { muteHttpExceptions: true }).getContentText()); }
function qs_(o) { return Object.keys(o).map(k => encodeURIComponent(k) + '=' + encodeURIComponent(o[k])).join('&'); }
function pick_(a) { return a[Math.floor(Math.random() * a.length)]; }
function shuffle_(a) { return a.slice().sort(() => Math.random() - 0.5); }
function today_() { return Utilities.formatDate(new Date(), 'Asia/Seoul', 'yyyy-MM-dd'); }
