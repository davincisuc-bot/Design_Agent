# -*- coding: utf-8 -*-
"""이미지 언어 번역기(app/translator)용 데이터를 DB에서 뽑는다.  python3 -X utf8 scripts/build_translator.py"""
import json, glob, os, re, collections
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
