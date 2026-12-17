import json, os, sys
from concurrent.futures import ThreadPoolExecutor
from gm import ask
exec(open('../book_mv.py').read())
MV=[b[1] for b in BOOK]
S=json.load(open('subjects.json'))
COMMON='''
- "movement_40": 아래 목록에서 관련 있는 것만 정확한 이름으로 (없으면 []): {mv}
- 모든 설명·단어는 한국어. 단어 목록은 디자이너가 이미지 설명에 쓸 짧은 표현(1~4단어).
- "colors": 대표 색 3~6개, 각 {{"name":"한국어 색 이름","hex":"#RRGGBB","role":"주조색|보조색|강조색|배경색"}}
- "social_context": 당대 사회·경제·정치 배경과 이 대상의 관계 1~2문장. "tech_context": 당대 과학 기술·재료·생산 방식과의 관계 1~2문장.
- 확실하지 않은 사실은 쓰지 말고 "confidence"를 high|medium|low 로.
JSON 하나로만 답하세요.'''
PERSON='''디자인 영감 데이터베이스를 위해 다음 인물(또는 공방·회사)을 웹에서 조사하세요: "{name}" (참고: {hint}; 출처 목록: {src})
JSON 스키마:
{{"name_ko":"","name_en":"","role":"화가|디자이너|건축가|사진가|일러스트레이터|조각가|공방·회사|기타","years":"1902–1981","start_year":0,"end_year":0,"nationality":"","region":"서양|동양|기타",
"fields":["회화","가구"...],"movements":["소속·관련 사조"],"movement_40":[],
"summary":"디자인 관점의 핵심 특징 2~3문장",
"visual_traits":{{"form":[],"line":[],"composition":[],"texture":[],"material_technique":[],"light":[]}},
"mood_words":["감성 형용사 6개"],"colors":[],
"key_works":[{{"title":"원제 (한국어)","year":"","note":"한 줄"}}],
"social_context":"","tech_context":"",
"influenced_by":["인물·사조"],"influenced":["인물·사조"],"design_lessons":["디자이너가 가져올 점 2~3개"],"confidence":""}}
'''+COMMON
TOPIC='''디자인 영감 데이터베이스를 위해 다음 사조·주제를 웹에서 조사하세요: "{name}" (참고: {hint}; 출처: {src})
JSON 스키마:
{{"name_ko":"","name_en":"","type":"사조|시대|분야|주제|재료·기법","period":"1919–1933","start_year":0,"end_year":0,"origin":"발생 지역","region":"서양|동양|세계",
"fields":[],"key_people":["대표 인물 5~8"],"key_works":[{{"title":"","maker":"","year":""}}],"movement_40":[],
"summary":"디자인 관점의 핵심 특징 2~3문장",
"visual_traits":{{"form":[],"line":[],"composition":[],"texture":[],"material_technique":[],"light":[]}},
"mood_words":["감성 형용사 6개"],"colors":[],
"social_context":"","tech_context":"",
"preceded_by":["앞선 사조"],"followed_by":["뒤이은 사조"],"design_lessons":["2~3개"],"confidence":""}}
'''+COMMON
def job(s):
    p=f"out/{s['id']}.json"
    if os.path.exists(p): return
    tpl=PERSON if s["kind"]=="person" else TOPIC
    d,src=ask(tpl.format(name=s["name"],hint=s["hint"][:300],src="; ".join(s["sources"])[:300],mv=", ".join(MV)))
    if d is None: print("FAIL",s["id"],s["name"],flush=True); return
    d["_id"]=s["id"]; d["_query"]=s["name"]; d["_kind"]=s["kind"]; d["_sources"]=s["sources"]; d["_web"]=src
    json.dump(d,open(p,"w"),ensure_ascii=False,indent=1); print("ok",s["id"],d.get("name_ko"),flush=True)
with ThreadPoolExecutor(6) as ex: list(ex.map(job,S))
print("DONE",len(os.listdir('out')))
