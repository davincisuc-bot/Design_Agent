"""Write Gemini-friendly exports of the design network.

usage: python3 scripts/export_for_gemini.py RESEARCH_DIR LEX_JSON STUDY_XLSX OUT_DIR

Writes:
  design_network_for_gemini.md  one readable knowledge file, in time order
  people.csv, movements_topics.csv, colors.csv, lexicon.csv
"""
import csv, json, os, re, sys
from glob import glob
import openpyxl

TRAIT_KO = {"form": "형태", "line": "선", "composition": "구성", "texture": "질감",
            "material_technique": "재료·기법", "light": "빛"}


def j(v, sep=", "):
    if not v:
        return ""
    if isinstance(v, list):
        return sep.join(x if isinstance(x, str) else (x.get("title") or x.get("name") or json.dumps(x, ensure_ascii=False)) for x in v)
    return str(v)


def traits(d):
    t = d.get("visual_traits") or {}
    return "; ".join(f"{TRAIT_KO.get(k, k)}: {', '.join(v)}" for k, v in t.items() if v)


def colors(d):
    return ", ".join(f"{c.get('name')} {c.get('hex')} ({c.get('role', '')})" for c in d.get("colors") or [] if isinstance(c, dict))


def works(d):
    out = []
    for w in d.get("key_works") or []:
        if isinstance(w, dict):
            s = w.get("title", "")
            if w.get("maker"):
                s += f" — {w['maker']}"
            if w.get("year"):
                s += f" ({w['year']})"
            out.append(s)
        else:
            out.append(str(w))
    return "; ".join(out)


def main(rdir, lex_path, study, out):
    os.makedirs(out, exist_ok=True)
    R = [json.load(open(p)) for p in sorted(glob(os.path.join(rdir, "*.json")))]
    people = sorted([d for d in R if d["_kind"] == "person"], key=lambda d: d.get("start_year") or 9999)
    topics = sorted([d for d in R if d["_kind"] != "person"], key=lambda d: d.get("start_year") or 9999)
    lex = json.load(open(lex_path))
    wb = openpyxl.load_workbook(study, data_only=True)
    mv40 = [r for r in wb["서양 디자인사 40"].iter_rows(min_row=2, max_row=41, values_only=True)]

    L = ["# 디자인 연결망 지식 베이스 (Gemini용)", "",
         "이 파일은 디자인 에이전트의 공용 지식이다. 사조·작가·작품·시각 단어·색·당대의 사회/기술 배경을 시간 순서로 엮었다.",
         "출처 표시: [책] = 『한 권으로 읽는 20세기 디자인』 40개 사조 틀, [리서치] = Gemini 검색 기반 리서치(검증 필요, confidence 표기).",
         "이미지·단어 매칭을 할 때는 각 항목의 '시각 특징'과 '분위기 단어', '색'을 우선 참고하라.", ""]

    L += ["## 1. 서양 디자인사 40 사조 (시간순) [책]", ""]
    by_name = {}
    for d in topics:
        for key in (d.get("name_ko"), d.get("_query"), d.get("name_en")):
            if key:
                by_name[key.split(" (")[0]] = d
    cur = None
    for r in mv40:
        if r[1] != cur:
            cur = r[1]
            L += [f"### {cur}", ""]
        L.append(f"#### {r[2]} ({r[3]}) · {r[4]} · {r[5]}")
        L.append(f"- 대표: {r[6]}")
        L.append(f"- 특징[책]: {r[7]}")
        d = by_name.get(r[2].split(" (")[0]) or by_name.get(r[3])
        if d:
            L.append(f"- 요약[리서치·{d.get('confidence', '?')}]: {d.get('summary', '')}")
            if traits(d):
                L.append(f"- 시각 특징: {traits(d)}")
            if d.get("mood_words"):
                L.append(f"- 분위기 단어: {j(d['mood_words'])}")
            if colors(d):
                L.append(f"- 색: {colors(d)}")
            if works(d):
                L.append(f"- 대표 작품: {works(d)}")
            if d.get("social_context"):
                L.append(f"- 사회 배경: {d['social_context']}")
            if d.get("tech_context"):
                L.append(f"- 기술 배경: {d['tech_context']}")
            if d.get("preceded_by") or d.get("followed_by"):
                L.append(f"- 앞선 흐름 → 이후 흐름: {j(d.get('preceded_by'))} → {j(d.get('followed_by'))}")
            if d.get("design_lessons"):
                L.append(f"- 디자인 교훈: {j(d['design_lessons'], ' / ')}")
        L.append("")

    L += ["## 2. 주제·사조 리서치 (TASCHEN 주제 포함, 시간순) [리서치]", ""]
    for d in topics:
        L.append(f"### {d.get('name_ko') or d['_query']} ({d.get('name_en', '')}) · {d.get('period', '')} · {d.get('origin', '')}")
        L.append(f"- 분야: {j(d.get('fields'))} · 관련 40사조: {j(d.get('movement_40'))} · 신뢰도: {d.get('confidence', '?')}")
        for label, v in (("요약", d.get("summary")), ("시각 특징", traits(d)), ("분위기 단어", j(d.get("mood_words"))),
                         ("색", colors(d)), ("핵심 인물", j(d.get("key_people"))), ("대표 작품", works(d)),
                         ("사회 배경", d.get("social_context")), ("기술 배경", d.get("tech_context"))):
            if v:
                L.append(f"- {label}: {v}")
        L.append("")

    L += ["## 3. 작가·디자이너 리서치 (출생순) [리서치]", ""]
    for d in people:
        L.append(f"### {d.get('name_ko') or d['_query']} ({d.get('name_en', '')}) · {d.get('years', '')} · {d.get('nationality', '')}")
        L.append(f"- 역할: {d.get('role', '')} · 분야: {j(d.get('fields'))} · 사조: {j(d.get('movements'))} · 신뢰도: {d.get('confidence', '?')}")
        for label, v in (("요약", d.get("summary")), ("시각 특징", traits(d)), ("분위기 단어", j(d.get("mood_words"))),
                         ("색", colors(d)), ("대표 작품", works(d)), ("영향 받음", j(d.get("influenced_by"))),
                         ("영향 줌", j(d.get("influenced"))), ("사회 배경", d.get("social_context")),
                         ("기술 배경", d.get("tech_context")), ("디자인 교훈", j(d.get("design_lessons"), " / "))):
            if v:
                L.append(f"- {label}: {v}")
        L.append("")

    L += ["## 4. 색상 심리 (30색) [리서치]", ""]
    for c in lex["colors"]:
        L.append(f"### {c['name_ko']} ({c.get('name_en', '')}) {c.get('hex', '')}")
        if c.get("palette"):
            L.append("- 구성색: " + ", ".join(f"{p['name']} {p['hex']} ({p['direction']}·{p['season']})" for p in c["palette"]))
        L.append(f"- 온도: {c.get('temperature')} · 무게: {c.get('weight')}")
        L.append(f"- 긍정: {j(c.get('positive'))} / 부정: {j(c.get('negative'))}")
        L.append(f"- 분위기 단어: {j(c.get('mood_words'))}")
        L.append(f"- 서양: {c.get('western_meaning')}")
        L.append(f"- 동양·한국: {c.get('eastern_meaning')}")
        L.append(f"- 디자인 활용: {j(c.get('design_use'), ' / ')}")
        L.append(f"- 사조·작가: {j(c.get('movements_artists'))}")
        L.append("")
    L += ["### 색상 심리 단어", ""]
    for cat in lex["psych_vocab"]["categories"]:
        L.append(f"- {cat['name']}: {', '.join(cat['words'])}")
    L.append("")

    L += ["## 5. 시각 단어 사전 v2 (16개 층위, 반대말 포함)", ""]
    for cat, d in lex["vocab"].items():
        L.append(f"### {cat}")
        L.append(", ".join(f"{w['word']}↔{w['opposite']}" if w.get("opposite") else w["word"] for w in d.get("words", [])))
        L.append("")
    open(os.path.join(out, "design_network_for_gemini.md"), "w").write("\n".join(L))

    def wcsv(name, head, rows):
        with open(os.path.join(out, name), "w", newline="", encoding="utf-8-sig") as f:
            w = csv.writer(f)
            w.writerow(head)
            w.writerows(rows)

    wcsv("people.csv", ["id", "이름", "영문", "생몰", "국적", "권역", "역할", "분야", "사조", "40사조", "요약", "시각 특징", "분위기 단어",
                        "색", "대표 작품", "영향 받음", "영향 줌", "사회 배경", "기술 배경", "디자인 교훈", "신뢰도", "출처"],
         [[d["_id"], d.get("name_ko"), d.get("name_en"), d.get("years"), d.get("nationality"), d.get("region"), d.get("role"),
           j(d.get("fields")), j(d.get("movements")), j(d.get("movement_40")), d.get("summary"), traits(d), j(d.get("mood_words")),
           colors(d), works(d), j(d.get("influenced_by")), j(d.get("influenced")), d.get("social_context"), d.get("tech_context"),
           j(d.get("design_lessons"), " / "), d.get("confidence"), j(d.get("_sources"))] for d in people])
    wcsv("movements_topics.csv", ["id", "이름", "영문", "구분", "시기", "발생지", "권역", "분야", "40사조", "요약", "시각 특징", "분위기 단어",
                                  "색", "핵심 인물", "대표 작품", "앞선 흐름", "이후 흐름", "사회 배경", "기술 배경", "디자인 교훈", "신뢰도", "출처"],
         [[d["_id"], d.get("name_ko"), d.get("name_en"), d.get("type"), d.get("period"), d.get("origin"), d.get("region"),
           j(d.get("fields")), j(d.get("movement_40")), d.get("summary"), traits(d), j(d.get("mood_words")), colors(d),
           j(d.get("key_people")), works(d), j(d.get("preceded_by")), j(d.get("followed_by")), d.get("social_context"),
           d.get("tech_context"), j(d.get("design_lessons"), " / "), d.get("confidence"), j(d.get("_sources"))] for d in topics])
    wcsv("colors.csv", ["색", "영문", "HEX", "온도", "무게", "긍정", "부정", "분위기 단어", "서양 의미", "동양·한국 의미", "디자인 활용", "사조·작가"],
         [[c["name_ko"], c.get("name_en"), c.get("hex"), c.get("temperature"), c.get("weight"), j(c.get("positive")), j(c.get("negative")),
           j(c.get("mood_words")), c.get("western_meaning"), c.get("eastern_meaning"), j(c.get("design_use"), " / "),
           j(c.get("movements_artists"))] for c in lex["colors"]])
    rows = [[cat, w["word"], w.get("opposite"), w.get("note")] for cat, d in lex["vocab"].items() for w in d.get("words", [])]
    rows += [["색상 심리 · " + cat["name"], w, "", ""] for cat in lex["psych_vocab"]["categories"] for w in cat["words"]]
    wcsv("lexicon.csv", ["층위", "단어", "반대말", "설명"], rows)
    print("md lines", len(L), "people", len(people), "topics", len(topics), "lexicon", len(rows))


if __name__ == "__main__":
    main(*sys.argv[1:5])
