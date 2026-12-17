# 디자인 연결망 DB

영감을 줄 수 있는 이미지 소스를 **역사 순서**로 엮은 연결망입니다. 사조, 작가, 작품, 핵심 단어, 색, 당대의 사회·기술 배경이 서로 연결되어 있습니다.

| 파일 | 용도 |
|---|---|
| `design_network_for_gemini.md` | Gemini/Claude에 그대로 주는 지식 파일. 40 사조 시간순 → 주제 → 작가 → 색상 심리 → 단어 사전 순서 |
| `design_network.sqlite` | `nodes(id, kind, name, start_year, attrs)`, `edges(src, rel, dst, source)` 두 표 |
| `design_network.json` | 같은 내용(JSON) |
| `people.csv`, `movements_topics.csv` | 리서치 결과 표 |
| `colors.csv` | 색상 심리 30색 |
| `lexicon.csv` | 시각 단어 사전 v2 (16 층위 + 색상 심리 단어) |

**노드 종류:** period, movement, person, topic, work, word, color, tech_event, social_event, book, image, stub(이름만 있는 연결점)

**연결 종류:** in_period, belongs_to, made, example_of, influenced_by, influenced, preceded_by, followed_by, evokes, uses_color, close_to, part_of, opposite_of, enabled, shaped, covers, by, candidate_word

**출처와 신뢰도**
- 40 사조 틀: 『한 권으로 읽는 20세기 디자인』
- `data/research/out/*.json`: 대부분 Gemini 리서치(구글 검색 근거)이고, 40 사조(s153–s192)는 Claude가 지식으로 작성했습니다(`_author: claude`). 둘 다 **검증 필요**입니다.

다시 만들기:
```
python3 scripts/build_network.py data/research/out data/research/lex_out.json data/research/words_plus.json exports/design_agent_study.xlsx data/network
python3 scripts/export_for_gemini.py data/research/out data/research/lex_out.json exports/design_agent_study.xlsx data/network
```
남은 리서치 이어서 하기: Gemini 키를 `GEMINI_API_KEY`에 넣고 `data/research` 폴더에서 `python3 ../../scripts/research/run.py`를 실행하면(같은 폴더에 gm.py가 필요해요), 이미 있는 파일은 건너뜁니다.
