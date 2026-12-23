# -*- coding: utf-8 -*-
"""번역기 페이지에 쌓인 피드백을 저장소로 옮긴다.
Claude가 db_list(slug=29b1d69d-…, collection=feedback, as_file=true)로 받은 파일을 넘긴다.
python3 -X utf8 scripts/import_feedback.py <받은 파일>   그다음 build_network.py를 돌린다.
저장소가 공개라 이미지와 이미지 설명은 옮기지 않고 단어·층위·계보·이미지 번호만 적는다."""
import json, os, sys, collections
R = os.path.abspath(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")) + "/"
L = json.load(open(R + "data/research/lex_out.json"))
LAYERS = set(L["vocab"]) | {c["name"] for c in L["psych_vocab"]["categories"]}
P = R + "data/feedback/feedback.json"
S = lambda x: x.strip()[:60] if isinstance(x, str) else ""
out = {}
for line in open(sys.argv[1]):
    if "{" not in line:
        continue
    r = json.loads(line[line.index("{"):])
    d = r.get("data")
    if not isinstance(d, dict) or not isinstance(d.get("words"), list):
        continue
    ws = [dict(word=S(w.get("word")), layer=w["layer"], note=S(w.get("note")), opposite=S(w.get("opposite"))) for w in d["words"] if S(w.get("word")) and w.get("layer") in LAYERS]
    out[r["id"]] = dict(id=r["id"], at=S(d.get("at")), asset=S(d.get("asset")), lineage=S(d.get("lineage")), words=ws, ok=[S(w) for w in d.get("ok", [])], no=[S(w) for w in d.get("no", [])])
os.makedirs(os.path.dirname(P), exist_ok=True)
json.dump(sorted(out.values(), key=lambda x: x["at"]), open(P, "w"), ensure_ascii=False, indent=1)
c = collections.Counter(w["word"] for f in out.values() for w in f["words"])
print("피드백", len(out), "단어", len(c), "두 번 이상 나온 단어", [w for w, n in c.items() if n > 1])
print("자주 틀린 단어", collections.Counter(w for f in out.values() for w in f["no"]).most_common(10))
