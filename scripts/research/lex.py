import json
from concurrent.futures import ThreadPoolExecutor
from gm import ask
old=[w for w,_ in json.load(open('../words_plus.json'))]
COLORS="빨강, 주황, 노랑, 연두, 초록, 청록(틸), 하늘색, 파랑, 남색(네이비), 보라, 라벤더, 분홍, 마젠타, 코랄, 버건디, 갈색, 테라코타, 베이지, 아이보리, 흰색, 회색, 차콜, 검정, 금색, 은색, 올리브, 머스타드, 에메랄드, 민트, 오방색(한국 전통 오색)"
def colors():
    out=[]
    for chunk in [COLORS.split(", ")[i:i+8] for i in range(0,30,8)]:
        d,_=ask(f'''디자인 영감 DB용 색상 심리 자료를 웹에서 조사하세요. 색: {", ".join(chunk)}
각 색마다 JSON 배열 원소: {{"name_ko":"","name_en":"","hex":"#RRGGBB","temperature":"따뜻함|차가움|중성","weight":"가벼움|중간|무거움",
"positive":["긍정 심리 연상 5"],"negative":["부정 연상 3"],"mood_words":["디자이너가 쓰는 감성 단어 6"],
"western_meaning":"서양 문화 의미 1문장","eastern_meaning":"동양·한국 문화 의미 1문장(오방색 관계 포함 가능)",
"design_use":["브랜드·공간·제품 활용 예 2"],"movements_artists":["이 색을 대표적으로 쓴 사조·작가 3"],"evidence":"연구 근거가 있는 연상인지, 문화적 관습인지 짧게"}}
한국어로, JSON 배열 하나로만 답하세요.''')
        out+=d if isinstance(d,list) else d.get("colors",[])
    return out
def vocab_psych():
    d,_=ask('''색상 심리학과 배색 관련 디자이너 어휘를 한국어로 모아 주세요. 범주: 온도감, 무게감·밀도, 명도감, 채도감, 심리 효과, 배색·조화 방식, 색 관련 분위기 표현.
각 범주 12~18개, 짧은 표현(1~4단어). 예: "따뜻한 난색 계열", "진정시키는", "보색 대비", "톤온톤".
JSON 하나로만: {"categories":[{"name":"범주","words":["..."]}]}''',search=False)
    return d
CATS={"형태":"기하·유기 형태, 볼륨, 실루엣","선·윤곽":"선의 굵기·속도·성격","구성·레이아웃":"그리드, 정렬, 여백, 위계","비례·스케일":"비율, 크기 대비","질감·표면":"촉각적 표면 표현","재료":"디자인·공예·건축 재료","빛·명암":"조명, 그림자, 대비","공간·깊이감":"원근, 레이어, 개방감","움직임·리듬":"반복, 흐름, 동세","타이포그래피":"서체 성격, 조판 표현","장식·패턴":"문양, 모티프, 반복 패턴","분위기·정서":"감성 형용사(기존과 다른 것)","시대감":"특정 시대를 떠올리게 하는 표현","문화·지역감":"지역 미감 표현(한국·일본·북유럽·지중해 등)","사진·영상 기법":"구도, 렌즈, 노출, 색감","공예·제작 기법":"손기술·생산 기법"}
def vocab(cat):
    d,_=ask(f'''디자인 영감 DB의 단어 사전을 넓히려 합니다. 범주 "{cat}" ({CATS[cat]})에 해당하는, 디자이너가 이미지를 설명할 때 실제 쓰는 한국어 표현 30개를 주세요.
짧게(1~4단어), 서로 겹치지 않게, 아래 기존 단어와 중복 없이. 각 표현에 반대 성격의 표현이 있으면 함께.
기존: {", ".join(old)}
JSON 하나로만: {{"words":[{{"word":"","opposite":"","note":"한 줄 뜻"}}]}}''',search=False)
    return cat,d
with ThreadPoolExecutor(6) as ex:
    fc=ex.submit(colors); fp=ex.submit(vocab_psych); fv=list(ex.map(vocab,CATS))
json.dump({"colors":fc.result(),"psych_vocab":fp.result(),"vocab":{c:d for c,d in fv}},open('lex_out.json','w'),ensure_ascii=False,indent=1)
r=json.load(open('lex_out.json'));print(len(r["colors"]),[ (c,len((d or {}).get("words",[]))) for c,d in r["vocab"].items()], [len(c["words"]) for c in r["psych_vocab"]["categories"]])
