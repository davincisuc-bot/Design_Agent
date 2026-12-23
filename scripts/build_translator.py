# -*- coding: utf-8 -*-
"""이미지 언어 번역기(app/translator)용 데이터를 DB에서 뽑는다.  python3 -X utf8 scripts/build_translator.py"""
import json, glob, os, re, collections, unicodedata
R = os.path.abspath(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")) + "/"
L = json.load(open(R + "data/research/lex_out.json"))
GROUPS = [
    ("첫인상", "보자마자 어떤 느낌인가", ["분위기·정서"]),
    ("색", "어떤 온도와 무게의 색인가", [c["name"] for c in L["psych_vocab"]["categories"]]),
    ("형태", "무엇이 어떤 선으로 그려졌나", ["형태", "선·윤곽", "장식·패턴", "타이포그래피"]),
    ("구도", "어떻게 놓이고 움직이나", ["구성·레이아웃", "비례·스케일", "공간·깊이감", "움직임·리듬"]),
    ("표면", "만지면 어떻고 무엇으로 만들었나", ["질감·표면", "재료", "빛·명암", "사진·영상 기법", "공예·제작 기법"]),
    ("시대·문화", "언제 어디의 말투인가", ["시대감", "문화·지역감"]),
]
G = {l: i for i, g in enumerate(GROUPS) for l in g[2]}
words, seen = [], set()


def add(layer, w, opp="", note=""):
    if w not in seen:
        seen.add(w)
        words.append([G[layer], layer, w, opp, note])


for layer, v in L["vocab"].items():
    for w in v["words"]:
        add(layer, w["word"], w.get("opposite", ""), w.get("note", ""))
for c in L["psych_vocab"]["categories"]:
    for w in c["words"]:
        add(c["name"], w if isinstance(w, str) else w["word"])
docs, mood = [], collections.Counter()
for f in sorted(glob.glob(R + "data/research/out/*.json"), key=lambda p: int(re.findall(r"s(\d+)", p)[-1])):
    d = json.load(open(f))
    t = d.get("visual_traits") or {}
    tr = [x for v in t.values() for x in (v if isinstance(v, list) else [v])]
    mood.update(set(d.get("mood_words", [])))
    docs.append(dict(id=d["_id"], k=d["_kind"], n=d["name_ko"], y=d.get("years") or d.get("period") or "", s=(d.get("summary") or "")[:150],
                     mv=d.get("movement_40", []), m=d.get("mood_words", []), t=tr,
                     c=[c["hex"] for c in d.get("colors", []) if re.fullmatch(r"#[0-9A-Fa-f]{6}", c.get("hex", ""))],
                     u=(d.get("_web") or [""])[0]))
for w, n in mood.most_common():
    if n >= 3:
        add("분위기·정서", w)
colors = [dict(n=c["name_ko"], h=c["hex"], p=c["positive"], g=c["negative"], m=c["mood_words"], e=c["eastern_meaning"]) for c in L["colors"]]
O = R + "app/translator/"
json.dump(dict(groups=[g[:2] for g in GROUPS], words=words, colors=colors), open(O + "lexicon.json", "w"), ensure_ascii=False, indent=0)
with open(O + "docs.json", "w") as f:
    f.write("[\n" + ",\n".join(json.dumps(d, ensure_ascii=False) for d in docs) + "\n]")
print("단어", len(words), collections.Counter(GROUPS[w[0]][0] for w in words), "문서", len(docs), collections.Counter(d["k"] for d in docs))
print({f: os.path.getsize(O + f) // 1024 for f in ("lexicon.json", "docs.json")}, "KB")

# 계보 보드 40개
imgs = json.load(open(O + "lineage/images.json")) if os.path.exists(O + "lineage/images.json") else {}
raw = {json.load(open(f))["name_ko"]: json.load(open(f)) for f in glob.glob(R + "data/research/out/*.json")}
key = lambda s: re.sub(r"\(.*?\)|[\s·.,'’\-]", "", s).lower()
idx = {}
for n, d in raw.items():
    if d["_kind"] == "person":
        idx.setdefault(key(n), d)


ALIAS = {"라슬로 모호이너지": "라슬로 모홀리나지", "테오 반 두스뷔르흐": "테오 판 되스뷔르흐", "안토니오 산텔리아": "안토니오 산텔리아"}


def person(n, mv):
    d = idx.get(key(ALIAS.get(n, n)))
    if not d:  # 표기가 조금 달라도 성이 같고 같은 사조에 속하면 같은 사람으로 본다
        c = [v for v in raw.values() if v["_kind"] == "person" and mv in v.get("movement_40", []) and re.sub(r"\(.*", "", v["name_ko"]).split()[-1:] == re.sub(r"\(.*", "", n).split()[-1:]]
        d = c[0] if len(c) == 1 else None
    return dict(n=n, y=d.get("years"), r=d.get("role"), s=d["summary"][:130], u=(d.get("_web") or [""])[0]) if d else dict(n=n)


L40 = []
for i in range(153, 193):
    d = json.load(open(R + f"data/research/out/s{i}.json"))
    n = d["movement_40"][0]
    slug = re.sub(r"[^a-z0-9]+", "-", re.sub(r"\(.*?\)", "", unicodedata.normalize("NFKD", d["name_en"].lower()).encode("ascii", "ignore").decode())).strip("-")
    L40.append(dict(id=d["_id"], n=n, en=d["name_en"], slug=slug, y=d["period"], o=d["origin"], f=d.get("fields", []), s=d["summary"], t=d["visual_traits"], m=d["mood_words"],
                    c=d["colors"], p=[person(x, n) for x in d["key_people"]], w=d["key_works"], so=d["social_context"], te=d["tech_context"], a=d["preceded_by"], b=d["followed_by"],
                    l=d["design_lessons"], more=[x["n"] for x in docs if x["k"] != "movement" and n in x["mv"] and x["n"] not in d["key_people"]][:14], img=imgs.get(d["_id"], [])))
assert len({x["slug"] for x in L40}) == 40
json.dump(L40, open(O + "lineage.json", "w"), ensure_ascii=False, indent=0)
print("보드", len(L40), "이미지 있는 보드", sum(bool(x["img"]) for x in L40), "연결된 작가", sum("s" in p for x in L40 for p in x["p"]), "/", sum(len(x["p"]) for x in L40))
