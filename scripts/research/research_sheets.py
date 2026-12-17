# exec'd from make_study.py: adds research, color and lexicon v2 sheets
import csv as _csv
ND='/home/user/design_agent/data/network/'
def rd(n): return list(_csv.reader(open(ND+n,encoding='utf-8-sig')))
P=rd('people.csv'); ws=sheet('리서치 · 인물',P[0],P[1:],[6,16,22,12,12,8,18,20,22,22,60,60,30,40,50,26,26,46,46,46,8,24])
ws.cell(len(P)+2,2,'Gemini가 구글 검색을 근거로 정리한 내용이에요(검증 필요). 신뢰도 열을 함께 보세요.').font=Font(name=F,italic=True,size=9)
Tp=rd('movements_topics.csv'); ws=sheet('리서치 · 사조·주제',Tp[0],Tp[1:],[6,18,22,10,12,14,8,20,22,60,60,30,40,30,50,26,26,46,46,46,8,24])
ws.cell(len(Tp)+2,2,'Gemini가 구글 검색을 근거로 정리한 내용이에요(검증 필요). 40개 사조(s153~s192)는 Gemini 크레딧 소진으로 Claude가 지식 기반으로 작성했어요(출처 열 참고, 검증 필요).').font=Font(name=F,italic=True,size=9)
Cc=rd('colors.csv'); ws=sheet('색상 심리',['견본']+Cc[0],[['']+r for r in Cc[1:]],[7,12,20,10,8,8,26,26,30,50,50,46,34])
for i,r in enumerate(Cc[1:],2):
    h=(r[2] or '').lstrip('#')
    if len(h)==6: ws.cell(i,1).fill=PatternFill('solid',fgColor=h.upper())
_lex=json.load(open(S+'research/lex_out.json'))
_r=len(Cc)+2
for c in _lex['colors']:
    for p in c.get('palette') or []:
        _r+=1; ws.cell(_r,1).fill=PatternFill('solid',fgColor=p['hex'].lstrip('#')); ws.cell(_r,2,f"{c['name_ko']} · {p['name']}").font=body; ws.cell(_r,4,p['hex']).font=body; ws.cell(_r,5,f"{p['direction']} · {p['season']}").font=body
Lx=rd('lexicon.csv')
ws=sheet('단어 사전 v2',['번호']+Lx[0]+['카드에 추가'],[[i+1]+r+['예'] for i,r in enumerate(Lx[1:])],[7,24,26,22,50,10])
ws.cell(len(Lx)+2,2,'카드(words 탭)에 이 단어들을 모두 추가했어요. 기존 186개 + 새 575개(중복 제외) = 761개.').font=Font(name=F,italic=True,size=9)
import sqlite3 as _sq
_c=_sq.connect(ND+'design_network.sqlite')
KO={'period':'시기','movement':'사조','person':'인물','topic':'주제','work':'작품','word':'단어','color':'색','tech_event':'기술 사건','social_event':'사회 사건','book':'책','image':'우리 이미지','stub':'이름만 있는 연결점'}
RK={'in_period':'시기에 속함','belongs_to':'사조에 속함','made':'만듦','example_of':'대표 사례','influenced_by':'영향 받음','influenced':'영향 줌','preceded_by':'앞선 흐름','followed_by':'이후 흐름','evokes':'불러일으키는 단어','uses_color':'쓰는 색','close_to':'가까운 기본색','part_of':'구성색','opposite_of':'반대말','enabled':'기술이 가능하게 함','shaped':'사회가 형성함','covers':'책이 다룸','by':'작가','candidate_word':'카드 후보 단어'}
rows=[['노드',KO.get(k,k),k,n] for k,n in _c.execute('select kind,count(*) from nodes group by kind order by 4 desc' if False else 'select kind,count(*) c from nodes group by kind order by c desc')]
rows+=[['연결',RK.get(k,k),k,n] for k,n in _c.execute('select rel,count(*) c from edges group by rel order by c desc')]
ws=sheet('연결망 요약',['구분','이름','코드','개수'],rows,[10,24,18,10])
_r=len(rows)+3
for t in ['파일: data/network/design_network.sqlite (nodes·edges 표), design_network.json, design_network_for_gemini.md',
          '예) 바우하우스와 연결된 모든 것: select * from edges where src like "movement:바우하우스%" or dst like "movement:바우하우스%"',
          '예) 빨강이 불러일으키는 단어: select dst from edges where src="color:빨강" and rel="evokes"']:
    ws.cell(_r,1,t).font=body; _r+=1
r=wb['요약'].max_row+2; ws=wb['요약']
ws.cell(r,1,'리서치 · 연결망').font=Font(name=F,bold=True)
for k,v in [('리서치 인물 수',f"=COUNTA('리서치 · 인물'!A2:A{len(P)})"),('리서치 사조·주제 수',f"=COUNTA('리서치 · 사조·주제'!A2:A{len(Tp)})"),('색상 심리 색 수',f"=COUNTA('색상 심리'!B2:B{len(Cc)})"),('단어 사전 v2 단어 수',f"=COUNTA('단어 사전 v2'!C2:C{len(Lx)})"),('연결망 노드 수',_c.execute('select count(*) from nodes').fetchone()[0]),('연결망 연결 수',_c.execute('select count(*) from edges').fetchone()[0])]:
    r+=1; ws.cell(r,1,k).font=body; ws.cell(r,2,v).font=body
