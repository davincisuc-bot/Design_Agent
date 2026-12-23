"""Build the design-inspiration network DB from research JSON, lexicon and image list.

Usage: python3 scripts/build_network.py RESEARCH_DIR LEX_JSON WORDS_JSON STUDY_XLSX OUT_DIR
Writes OUT_DIR/design_network.sqlite, design_network.json and design_network_for_gemini.md.
Nodes: period, movement, person, topic, work, word, color, tech_event, social_event, book, image.
Edges carry a relation name and where the link came from (research, book, db, timeline).
"""
import json, os, re, sqlite3, sys
from glob import glob

import openpyxl

PERIODS = [("p1", "근대 디자인의 태동", 1850, 1914), ("p2", "모더니즘과 아방가르드", 1900, 1945),
           ("p3", "전후 디자인과 대중문화", 1945, 1975), ("p4", "모던 이후", 1975, 2030)]
# Timeline events also shown on the whiteboard: (year, end, text, movements it fed)
TECH = [(1851, None, "철·유리 조립 건축 (수정궁)", []), (1856, None, "베서머 제강법", []),
        (1859, None, "곡목 가공 (토네트 의자 대량생산)", []), (1879, None, "전구·전기", []),
        (1885, None, "철골 고층·엘리베이터", []), (1890, None, "컬러 석판 인쇄", ["아르누보"]),
        (1907, None, "베이클라이트 (첫 합성 플라스틱)", ["아르데코"]), (1913, None, "포드 조립 라인", ["독일공작연맹"]),
        (1925, None, "강관 휘기", ["바우하우스"]), (1927, None, "라디오 보급", ["아르데코"]),
        (1934, None, "항공·공기역학", ["유선형"]), (1946, None, "합판·유리섬유 성형", ["미드센추리 모던(컨템퍼러리 스타일)", "유기적 디자인"]),
        (1957, None, "헬베티카·사진 식자", ["스위스 국제 타이포 양식"]), (1960, None, "사출 성형 플라스틱", ["스페이스 에이지", "팝"]),
        (1969, None, "아폴로 11호 달 착륙", ["스페이스 에이지"]), (1972, None, "마이크로칩·전자 제품 소형화", ["하이테크"]),
        (1984, None, "매킨토시·DTP", ["뉴웨이브 타이포그래피", "해체주의"]), (1991, None, "월드와이드웹", ["디지털·블롭 디자인"]),
        (1995, None, "CAD·3D 모델링", ["디지털·블롭 디자인"])]
SOCIAL = [(1850, 1900, "산업혁명·도시화", ["미술공예운동"]), (1851, None, "런던 만국박람회", ["미술공예운동"]),
          (1889, None, "파리 만국박람회", ["아르누보"]), (1914, 1918, "1차 세계대전", ["다다"]),
          (1917, None, "러시아 혁명", ["구성주의"]), (1929, None, "대공황", ["유선형"]),
          (1933, None, "나치 집권·디자이너 미국 이주", ["바우하우스", "국제주의 양식(모던 무브먼트)"]),
          (1939, 1945, "2차 세계대전", []), (1946, 1964, "전후 재건·베이비붐", ["미드센추리 모던(컨템퍼러리 스타일)"]),
          (1955, None, "TV 광고·소비사회", ["팝"]), (1968, None, "68혁명·반문화", ["안티 디자인·래디컬 디자인", "사이키델리아"]),
          (1973, None, "석유 파동", ["에코·지속가능 디자인"]), (1977, None, "청년 실업·펑크 문화", ["펑크"]),
          (1989, None, "베를린 장벽 붕괴·세계화", []), (1997, None, "교토 의정서·환경 위기", ["에코·지속가능 디자인"])]
TRAIT_LAYER = {"form": "형태", "line": "선·윤곽", "composition": "구성·레이아웃", "texture": "질감·표면",
               "material_technique": "재료·기법", "light": "빛·명암"}


def year_of(v):
    m = re.search(r"(1[0-9]{3}|20[0-9]{2})", str(v or ""))
    return int(m.group(1)) if m else None


def hex_rgb(h):
    h = (h or "").lstrip("#")
    return tuple(int(h[i:i + 2], 16) for i in (0, 2, 4)) if re.fullmatch(r"[0-9A-Fa-f]{6}", h) else None


class Net:
    def __init__(self):
        self.nodes, self.edges, self.alias = {}, set(), {}

    def node(self, kind, name, **attrs):
        key = self.alias.get(norm(name), None)
        if key and self.nodes[key]["kind"] in (kind, "stub"):
            n = self.nodes[key]
            if n["kind"] == "stub":
                n["kind"] = kind
            for k, v in attrs.items():
                if v not in (None, "", [], {}):
                    n["attrs"][k] = v
            return key
        key = f"{kind}:{name}"
        if key in self.nodes:
            return key
        self.nodes[key] = {"id": key, "kind": kind, "name": name, "attrs": {k: v for k, v in attrs.items() if v not in (None, "")}}
        self.alias.setdefault(norm(name), key)
        return key

    def add_alias(self, key, *names):
        for n in names:
            if n:
                self.alias.setdefault(norm(n), key)

    def find(self, name):
        return self.alias.get(norm(name))

    def link(self, a, rel, b, src):
        if a and b and a != b:
            self.edges.add((a, rel, b, src))


def norm(s):
    s = re.sub(r"\(.*?\)", "", str(s or "")).lower()
    return re.sub(r"[\s·.,'’\-&/]", "", s)


def main(rdir, lex_path, words_path, study_xlsx, out):
    os.makedirs(out, exist_ok=True)
    N = Net()
    for pid, name, a, b in PERIODS:
        N.node("period", name, start_year=a, end_year=b)
    wb = openpyxl.load_workbook(study_xlsx, data_only=True)
    # 40 movements
    for r in wb["서양 디자인사 40"].iter_rows(min_row=2, max_row=41, values_only=True):
        k = N.node("movement", r[2], name_en=r[3], period=r[4], origin=r[5], key_people=r[6], summary=r[7],
                   start_year=year_of(r[4]), framework="서양 디자인사 40")
        N.add_alias(k, r[3], r[2].split("(")[0])
    for r in wb["서양 디자인사 40"].iter_rows(min_row=2, max_row=41, values_only=True):
        pname = re.sub(r"^\d+\.\s*", "", r[1]).split(" (")[0]
        N.link(N.find(r[2]), "in_period", N.find(pname), "book")
    # research
    for p in sorted(glob(os.path.join(rdir, "*.json"))):
        d = json.load(open(p))
        kind = "person" if d.get("_kind") == "person" else ("movement" if d.get("_kind") == "movement" else "topic")
        name = d.get("name_ko") or d["_query"]
        if kind == "movement":
            k = N.find(d["_query"])
            N.nodes[k]["attrs"].update({x: d.get(x) for x in ("summary", "social_context", "tech_context", "end_year") if d.get(x)})
            N.nodes[k]["attrs"]["research"] = d
        else:
            k = N.node(kind, name, name_en=d.get("name_en"), years=d.get("years") or d.get("period"),
                       start_year=d.get("start_year") or None, end_year=d.get("end_year") or None,
                       region=d.get("region"), role=d.get("role") or d.get("type"), research=d)
        N.add_alias(k, d.get("name_en"), d["_query"], name)
    # second pass: edges from research
    for p in sorted(glob(os.path.join(rdir, "*.json"))):
        d = json.load(open(p))
        k = N.find(d["_query"])
        src = "research (Gemini)"
        for m in d.get("movement_40") or []:
            N.link(k, "belongs_to", N.find(m), src)
        for m in d.get("movements") or []:
            if not N.find(m):
                N.node("movement", m, framework="리서치에서 나온 사조")
            N.link(k, "belongs_to", N.find(m), src)
        for w in d.get("key_works") or []:
            t = w.get("title") if isinstance(w, dict) else str(w)
            if t:
                wk = N.node("work", t, year=w.get("year") if isinstance(w, dict) else None,
                            note=w.get("note") if isinstance(w, dict) else None)
                N.link(k if d.get("_kind") == "person" else N.find(w.get("maker", "")) or k, "made" if d.get("_kind") == "person" else "example_of", wk, src)
                if d.get("_kind") != "person":
                    N.link(wk, "example_of", k, src)
        for rel, field in (("influenced_by", "influenced_by"), ("influenced", "influenced"), ("preceded_by", "preceded_by"), ("followed_by", "followed_by")):
            for x in d.get(field) or []:
                t = N.find(x) or N.node("stub", x)
                N.link(k, rel, t, src)
        for x in d.get("key_people") or []:
            t = N.find(x) or N.node("stub", x)
            N.link(t, "belongs_to", k, src)
        for layer, words in (d.get("visual_traits") or {}).items():
            for w in words or []:
                N.link(k, "evokes", N.node("word", w, layer=TRAIT_LAYER.get(layer, layer), source="research"), src)
        for w in d.get("mood_words") or []:
            N.link(k, "evokes", N.node("word", w, layer="감성 형용사", source="research"), src)
        for c in d.get("colors") or []:
            if isinstance(c, dict) and hex_rgb(c.get("hex")):
                ck = N.node("color", f"{c.get('name', '')} {c['hex'].upper()}", hex=c["hex"].upper(), color_name=c.get("name"))
                N.link(k, "uses_color", ck, f"{src}; {c.get('role', '')}")
        y = d.get("start_year") or year_of(d.get("years") or d.get("period"))
        if y and N.nodes[k]["kind"] != "period":
            for pid, pn, a, b in PERIODS:
                if a <= (y + 30 if d.get("_kind") == "person" else y) < b:
                    N.link(k, "in_period", N.find(pn), "year")
                    break
    # color psychology
    lex = json.load(open(lex_path))
    base_colors = []
    for c in lex["colors"]:
        ck = N.node("color", c["name_ko"], hex=c.get("hex"), name_en=c.get("name_en"), temperature=c.get("temperature"),
                    weight=c.get("weight"), positive=c.get("positive"), negative=c.get("negative"),
                    western_meaning=c.get("western_meaning"), eastern_meaning=c.get("eastern_meaning"),
                    design_use=c.get("design_use"), movements_artists=c.get("movements_artists"), evidence=c.get("evidence"),
                    base=True)
        base_colors.append((ck, hex_rgb(c.get("hex"))))
        for pc in c.get("palette") or []:
            pk = N.node("color", f"{c['name_ko']} · {pc['name']}", hex=pc["hex"], note=f"{pc.get('direction','')} / {pc.get('season','')}")
            N.link(pk, "part_of", ck, "color psychology")
        for w in (c.get("positive") or []) + (c.get("negative") or []) + (c.get("mood_words") or []):
            N.link(ck, "evokes", N.node("word", w, layer="색상 심리", source="color psychology"), "color psychology (Gemini)")
        for x in c.get("movements_artists") or []:
            t = N.find(x.split(" (")[0]) or N.find((x.split("(") + [""])[1].rstrip(")"))
            N.link(t, "uses_color", ck, "color psychology (Gemini)")
    for cat in lex["psych_vocab"]["categories"]:
        for w in cat["words"]:
            N.node("word", w, layer="색상 심리 · " + cat["name"], source="color psychology")
    # palette colors -> nearest base color
    for k, n in list(N.nodes.items()):
        if n["kind"] == "color" and not n["attrs"].get("base"):
            rgb = hex_rgb(n["attrs"].get("hex"))
            if rgb:
                best = min(base_colors, key=lambda bc: sum((a - b) ** 2 for a, b in zip(rgb, bc[1] or (999, 999, 999))))
                N.link(k, "close_to", best[0], "hex distance")
    # vocabulary
    for w, layer in json.load(open(words_path)):
        N.node("word", w, layer=layer, source="card words v1")
    for cat, d in lex["vocab"].items():
        for w in (d or {}).get("words", []):
            wk = N.node("word", w["word"], layer=cat, note=w.get("note"), source="lexicon v2 (Gemini)")
            if w.get("opposite"):
                N.link(wk, "opposite_of", N.node("word", w["opposite"], layer=cat, source="lexicon v2 (Gemini)"), "lexicon v2")
    # timeline events
    for kind, rows in (("tech_event", TECH), ("social_event", SOCIAL)):
        for a, b, t, mvs in rows:
            ek = N.node(kind, t, start_year=a, end_year=b)
            for m in mvs:
                N.link(ek, "enabled" if kind == "tech_event" else "shaped", N.find(m), "timeline")
            for pid, pn, s, e in PERIODS:
                if s <= a < e:
                    N.link(ek, "in_period", N.find(pn), "year")
                    break
    # books
    for r in wb["참고 도서"].iter_rows(min_row=2, values_only=True):
        if r[0]:
            N.node("book", r[2], author=r[3], publisher=r[4], year=r[5], scope=r[6], url=r[8])
    # book chapter notes (data/books/*.json): chapter covers movement, figures are works by makers
    bdir = os.path.join(os.path.dirname(os.path.abspath(rdir.rstrip("/"))), "..", "books")
    for p in sorted(glob(os.path.join(bdir, "*.json"))):
        b = json.load(open(p))
        bk = N.find(b["book"]) or N.node("book", b["book"])
        ch = N.node("book_chapter", f"{b['book']} · {b['chapter']}", pages=b.get("pages"),
                    sections=[s["title"] for s in b.get("sections", [])])
        N.link(ch, "part_of", bk, "book")
        for mv in b.get("movements") or [b.get("movement", "")]:
            N.link(ch, "covers", N.find(mv), "book")
        for f in b.get("figures", []):
            wk = N.node("work", f["title"], year=f.get("year") or None, page=f.get("p"))
            mk = N.find(f["maker"])
            N.link(mk or N.node("stub", f["maker"]), "made", wk, "book")
            N.link(ch, "shows", wk, "book")
            if mk:
                N.link(ch, "covers", mk, "book")
    for r in wb["TASCHEN"].iter_rows(min_row=2, values_only=True):
        if not r[0]:
            continue
        bk = N.node("book", "TASCHEN · " + r[2], series=r[1], kind_of=r[3], url=r[9])
        N.link(bk, "covers", N.find(r[5]) if r[5] else None, "TASCHEN")
        subj = N.find(r[2].split(". ")[0]) or N.find(r[2].split(" (")[0])
        N.link(bk, "covers", subj, "TASCHEN")
    # our images
    for r in wb["작품"].iter_rows(min_row=2, values_only=True):
        if not r[0]:
            continue
        ik = N.node("image", f"#{r[0]} {r[2]}", group=r[1], region=r[4], field=r[6], year=r[7], license=r[8], url=r[10])
        N.link(ik, "by", N.find(r[3]), "db")
        N.link(ik, "belongs_to", N.find(r[5]), "db")
        for w in (r[9] or "").split(", "):
            if w:
                N.link(ik, "candidate_word", N.node("word", w, layer="카드 후보", source="card"), "card (Gemini)")
    # 번역기에서 사용자가 추가한 단어·이미지 (scripts/import_feedback.py가 만든다)
    fp = os.path.join(bdir, "..", "feedback", "feedback.json")
    for f in json.load(open(fp)) if os.path.exists(fp) else []:
        ik = N.node("image", f"피드백 {f['id']}", group="사용자 피드백", asset=f.get("asset"), added=f.get("at"))
        N.link(ik, "belongs_to", N.find(f.get("lineage") or ""), "user")
        for w in f["words"]:
            wk = N.node("word", w["word"], layer=w["layer"], note=w.get("note"), source="user feedback")
            N.link(ik, "evokes", wk, "user")
            if w.get("opposite"):
                N.link(wk, "opposite_of", N.node("word", w["opposite"], layer=w["layer"], source="user feedback"), "user")
        for w in f.get("ok", []):
            N.link(ik, "evokes", N.node("word", w), "user")
    write(N, out)


def write(N, out):
    nodes = [n for n in N.nodes.values()]
    edges = [{"src": a, "rel": r, "dst": b, "source": s} for a, r, b, s in sorted(N.edges)]
    db = os.path.join(out, "design_network.sqlite")
    if os.path.exists(db):
        os.remove(db)
    c = sqlite3.connect(db)
    c.execute("create table nodes(id text primary key, kind text, name text, start_year int, attrs text)")
    c.execute("create table edges(src text, rel text, dst text, source text)")
    c.executemany("insert into nodes values(?,?,?,?,?)", [(n["id"], n["kind"], n["name"], n["attrs"].get("start_year"),
                                                          json.dumps(n["attrs"], ensure_ascii=False)) for n in nodes])
    c.executemany("insert into edges values(?,?,?,?)", [(e["src"], e["rel"], e["dst"], e["source"]) for e in edges])
    c.execute("create index ix_e1 on edges(src)"); c.execute("create index ix_e2 on edges(dst)")
    c.commit()
    json.dump({"nodes": nodes, "edges": edges}, open(os.path.join(out, "design_network.json"), "w"), ensure_ascii=False)
    from collections import Counter
    print("nodes", Counter(n["kind"] for n in nodes), "edges", Counter(e["rel"] for e in edges))


if __name__ == "__main__":
    main(*sys.argv[1:6])
