import json, sqlite3
from openpyxl import load_workbook
from openpyxl.styles import Font, PatternFill, Alignment, Border, Side
from openpyxl.utils import get_column_letter
import os
H=os.path.dirname(os.path.abspath(__file__))+'/'
R=os.path.abspath(H+'../..')+'/'
wb=load_workbook(R+'exports/design_agent_artists.xlsx')
F='Arial'; hdr=Font(name=F,bold=True,color='FFFFFF'); body=Font(name=F,size=10); fill=PatternFill('solid',fgColor='1F2937')
bd=Border(bottom=Side(style='thin',color='D1D5DB'))
def sheet(title,heads,rows,widths,idx=None):
    ws=wb.create_sheet(title) if idx is None else wb.create_sheet(title,idx)
    ws.append(heads)
    for c in ws[1]: c.font=hdr; c.fill=fill; c.alignment=Alignment(vertical='center',wrap_text=True)
    for r in rows: ws.append(r)
    for row in ws.iter_rows(min_row=2):
        for c in row: c.font=body; c.alignment=Alignment(vertical='top',wrap_text=True); c.border=bd
    for i,w in enumerate(widths,1): ws.column_dimensions[get_column_letter(i)].width=w
    ws.freeze_panes='A2'; ws.auto_filter.ref=ws.dimensions
    return ws

# 1 작업 일지
log=[
("1. 기획","디자인 에이전트 구조 설계","말과 이미지를 짝짓는 공통 디자인 언어 DB + 개인 사전. 한 달 수집 후 생성 단계로.","구조도, 액션 플랜"),
("1. 기획","하루 30분 카드 방식 결정","이미지 옆 후보 단어를 고르기만(딸깍) 하면 되는 휴대폰 카드. 이미지는 Claude·Gemini가 찾아 넣음.","카드 화면"),
("2. 인프라","Google Drive DB 구축","Design Agent DB 시트(images·words·picks 탭)와 이미지 폴더. 컴퓨터가 꺼져 있어도 동작.","Design Agent DB"),
("2. 인프라","카드 연결","카드가 시트를 읽고, 고른 단어를 picks 탭에 저장.","카드 아티팩트"),
("2. 인프라","Gemini 야간 자동화","Apps Script가 매일 밤 Gemini로 이미지를 찾고·만들고 후보 단어를 붙이도록 설정.","Code.gs (설치 결과 대기 중)"),
("3. 이미지 수집","디자인 역사 18점","시카고 미술관·메트 미술관 퍼블릭 도메인(CC0): 포스터, 타이포, 로고, 제품, 패키지, 공간, 건축.","시트 2~19행"),
("3. 이미지 수집","분야 확장 26점","명화·사진·패션·일러스트·공예 20점 + 스타일 실험 생성 이미지 6점.","시트 20~45행"),
("4. 렉시콘 검토","Gemini Design_Lexicon_DB v1 검토","설명이 실제 이미지가 아닌 작가 일반론, 출처 다수가 위키백과, 가중치 대부분 4~5, 48점 중 약 37점 저작권, 반례 없음.","검토 의견"),
("4. 렉시콘 검토","Gemini Design_Lexicon_DB v2 검토","라이선스 등급·대비 사례·이미지 관찰이 추가되어 개선. 다만 회화가 서양·일본 위주, 한국은 도자 7점뿐.","검토 의견"),
("4. 렉시콘 검토","전문용어 60개를 후보 단어에 합침","기본 단어 186개 + 렉시콘 용어 60개 = 246개.","단어 사전 탭"),
("5. 이미지 수집","서양 명화 거장 19점","쇠라, 반 고흐, 모네, 호쿠사이, 칸딘스키, 페르메이르, 렘브란트, 클림트, 터너 등.","시트 46~64행"),
("5. 이미지 수집","한국 고전 17점 + 서양 근현대 7점","정선, 장승업, 김응원, 고려 수월관음도, 책거리, 민화 / 뭉크, 마르크, 보초니, 모딜리아니 등.","시트 65~88행"),
("6. 사조 생성","한국 현대미술 사조 20개","저작권이 있는 현대 작가 대신, 특정 작가를 모방하지 않는 사조 단위 이미지를 Gemini로 생성.","시트 89~108행"),
("6. 사조 생성","해외 사조 28개","바우하우스~아르테 포베라. 팝아트는 워홀과 너무 비슷해 다시 생성.","시트 109~136행"),
("5. 이미지 수집","무하 작품 4점 추가","사계, 데이지를 든 여인, 라 사마리텐, 사라 베르나르 (시카고 미술관 CC0). 무하는 모두 5점.","시트 137~140행"),
("8. 체계 정리","작가 서양/동양 구분 + 서양 디자인사 40 사조 틀","『한 권으로 읽는 20세기 디자인』 범위 기준. 이미지 139장을 40 사조에 연결: 25개 사조는 이미지 있음, 15개는 수집 필요.","서양 디자인사 40 탭"),
("8. 체계 정리","참고 도서 10권 + 클라시커 정전 156항목","페니 스파크 3권, 『디자인의 예술』, 해냄 클라시커 50 다섯 권(디자인·20세기 건축·서양건축·여성예술가·사진가)을 넣고 책별 대표 목록을 만들어 우리 DB와 대조. 온라인 목차가 가려져 있어 책의 범위를 바탕으로 재구성.","참고 도서, 클라시커 정전 탭"),
("8. 체계 정리","TASCHEN 13개 분야 161권 연결","TASCHEN 카탈로그(Basic Art, 건축·디자인, 그래픽, 소스북, 클래식, 미술, 사진, 영화, 팝 컬처, 스타일, 한정판 미술·패션, 클로스바운드)의 책을 사조·작가와 연결. 각 분야 첫 페이지 기준.","TASCHEN 탭"),
("7. 내 선택","카드 첫 사용","무하 '조디악' 1장을 봤고, 고른 단어 없이 넘어감.","나의 선택 기록 탭"),
("9. 리서치","Gemini로 작가·사조·주제 237건 리서치","TASCHEN 인물·주제, 40 사조, DB 작가를 구글 검색 근거로 조사: 시각 특징(형태·선·구성·질감·재료·빛), 분위기 단어, 색 팔레트, 대표 작품, 사회·기술 배경, 영향 관계, 디자인 교훈. 검증 필요.","리서치 · 인물 / 리서치 · 사조·주제 탭"),
("9. 리서치","색상 심리 30색","색마다 온도·무게·긍정/부정 연상·분위기 단어·서양/동양 의미·디자인 활용·관련 사조/작가. 색상 심리 단어 98개.","색상 심리 탭"),
("9. 리서치","단어 사전 v2","16개 층위 × 30단어(반대말 포함) + 색상 심리 단어. 카드 words 탭 186 → 761개.","단어 사전 v2 탭, 카드"),
("9. 리서치","연결망 DB","시기·사조·인물·작품·단어·색·기술/사회 사건·책·우리 이미지를 노드로, 영향·소속·색·단어 관계를 연결로 저장(SQLite·JSON). Gemini용 마크다운 지식 파일도 생성.","연결망 요약 탭, data/network"),
("9. 리서치","남은 리서치 89건 완료","Gemini 웹(API·크레딧 사용 없음)으로 인물 66건, 사조·주제 23건을 구글 검색 근거로 조사해 237건을 모두 채움. 참고한 웹페이지 주소도 함께 저장. 자료가 적은 인물은 신뢰도 낮음으로 표시. 연결망 DB와 엑셀 다시 생성.","data/research/out, data/network"),
("10. 책 기록","『한 권으로 읽는 20세기 디자인』 미술공예운동 장","책 10~37쪽 사진 13장을 장별 요점·도판 60점 목록으로 정리. 책에 나온 인물 40명·단체 15곳을 Gemini 웹으로 리서치(s238~s292). 메트 미술관 CC0 작품 20점(모리스·크레인·드 모건·드레서·번존스 등)을 이미지 DB에 추가.","data/books, 시트 141~160행"),
("10. 책 기록","『한 권으로 읽는 20세기 디자인』 아르누보 장","책 38~67쪽 사진 16장을 절별 요점·도판 46점 목록으로 정리. 책에 나온 인물 44명·단체·장소 17곳을 Gemini 웹으로 리서치(s293~s353). 클리블랜드 미술관 CC0 작품 26점(티파니·마조렐·랄리크·무하·비어즐리·부가티 등)을 이미지 DB에 추가.","data/books, 시트 161~186행"),
("10. 책 기록","『한 권으로 읽는 20세기 디자인』 기계미학 장 (+아르누보 68~69쪽)","책 70~97쪽 사진 14장을 절별 요점 18개·도판 87점 목록으로 정리하고, 아르누보 장에 가우디 부분(68~69쪽)을 보탬. 책에 나온 인물 73명·단체·장소·주제 43곳을 Gemini 웹으로 리서치(s354~s469). 클리블랜드 미술관 CC0 작품 19점(몬드리안·클레·슐레머·옌센·라이트·드레서·그리스 등)을 이미지 DB에 추가.","data/books, 시트 187~205행"),
]
sheet('작업 일지',['단계','작업','내용','결과물'],log,[16,34,80,26],1)

# 2 단어 사전
w=json.load(open(R+'data/research/words_plus.json'))
sheet('단어 사전',['번호','단어','종류'],[[i+1,a,b] for i,(a,b) in enumerate(w)],[8,28,22])

# 3 렉시콘 용어 / 4 대비 교훈
c=sqlite3.connect(R+'data/lexicon_v2.sqlite')
terms=c.execute('select id,dimension_kr,intensity,term_kr,term_en,definition_kr,visual_signatures_kr,anti_patterns_kr,opposite_term_kr from lexicon_terms order by id').fetchall()
sheet('디자인 렉시콘',['ID','차원','강도','용어','영문','정의','시각적 특징','잘못 쓰인 예','반대말'],[list(t) for t in terms],[7,16,10,20,22,50,46,40,18])
tn={t[0]:t[3] for t in terms}
wk={r[0]:f"{r[1] or ''} · {r[2] or ''}".strip(' ·') for r in c.execute('select id,coalesce(creator_kr,creator_en),coalesce(title_kr,title) from works')}
pairs=c.execute('select id,target_term_id,exemplar_work_id,contrast_work_id,boundary_lesson_kr from contrast_pairs order by id').fetchall()
sheet('대비 교훈',['ID','용어','좋은 예','대비되는 예','경계 교훈'],[[p[0],tn.get(p[1],p[1]),wk.get(p[2],p[2]),wk.get(p[3],p[3]),p[4]] for p in pairs],[7,18,30,30,90])

# 5 나의 선택 기록
picks=[["2026-12-16 12:14","알폰스 무하 · Zodiaque (\"La Plume\")","(없음)","(없음)","화려한, 격조 있는, 우아한, 금박 느낌, 풍성한, 부드러운 곡선, 클래식하게, 따뜻한, 아르데코, 몽환적인, 미니멀리즘","나"]]
sheet('나의 선택 기록',['시각','이미지','고른 단어','아닌 단어','보였지만 안 고른 단어','프로필'],picks,[18,34,16,16,60,8])

# 요약 보강
ws=wb['요약']; r=ws.max_row+2
ws.cell(r,1,'스터디 자료').font=Font(name=F,bold=True)
for k,v in [('후보 단어 수',f"=COUNTA('단어 사전'!B2:B{len(w)+1})"),('렉시콘 용어 수',f"=COUNTA('디자인 렉시콘'!A2:A{len(terms)+1})"),('대비 교훈 수',f"=COUNTA('대비 교훈'!A2:A{len(pairs)+1})"),('카드에서 고른 횟수',"=COUNTA('나의 선택 기록'!A2:A500)")]:
    r+=1; ws.cell(r,1,k).font=body; ws.cell(r,2,v).font=body
exec(open(H+'books.py').read())
ws=sheet('참고 도서',['번호','줄임 이름','책 제목','저자 / 역자','출판사','연도','다루는 범위','우리 DB에서의 쓰임','링크'],[[i+1]+list(b) for i,b in enumerate(REFS)],[6,18,40,34,14,8,48,40,40],2)
for r in range(2,len(REFS)+2):
    c=ws.cell(r,9); c.hyperlink=c.value; c.font=Font(name=F,size=10,color='1D4ED8',underline='single')
nw=wb['작품'].max_row
rows=[]
for i,c in enumerate(C):
    r=i+2
    rows.append([i+1,c[0],c[1],c[2],c[3],c[4],c[5],c[6],f'=IF(H{r}="",0,COUNTIF(작품!$D$2:$D${nw},H{r}))',f'=IF(I{r}=0,"수집 필요","있음")'])
ws=sheet('클라시커 정전',['번호','출처 도서','분야','작품·건물·제품','인물','연도','나라','우리 DB 작가명','우리 DB 이미지 수','상태'],rows,[6,26,16,34,34,12,14,16,10,10],3)
ws.cell(len(rows)+3,2,'해냄 클라시커 50 다섯 권과 100 Designs for a Modern World의 온라인 목차가 가려져 있어, 책 소개에 나온 범위·예시를 바탕으로 대표 항목을 재구성했어요. 실제 50선과 다를 수 있어요. 목차 사진을 주시면 그대로 맞출게요.').font=Font(name=F,size=9,italic=True)
r=wb['요약'].max_row+2; ws=wb['요약']
ws.cell(r,1,'참고 도서 · 정전').font=Font(name=F,bold=True)
for k,v in [('참고 도서 수',f"=COUNTA('참고 도서'!A2:A{len(REFS)+1})"),('정전 항목 수',f"=COUNTA('클라시커 정전'!A2:A{len(C)+1})"),('정전 중 이미지 있음',f"=COUNTIF('클라시커 정전'!J2:J{len(C)+1},\"있음\")"),('정전 중 수집 필요',f"=COUNTIF('클라시커 정전'!J2:J{len(C)+1},\"수집 필요\")")]:
    r+=1; ws.cell(r,1,k).font=body; ws.cell(r,2,v).font=body
exec(open(H+'taschen.py').read())
exec(open(H+'book_mv.py').read())
names=[b[1] for b in BOOK]
def mv40(link):
    key=link.split(' (')[0].split('·')[0].strip()
    for nm in names:
        base=nm.split('(')[0].split('·')[0].strip()
        if base==key or nm.startswith(key) and len(key)>1: return nm
    return ''
rows=[]
for i,(cat,title,typ,link,art) in enumerate(T):
    r=i+2; m=mv40(link)
    rows.append([i+1,cat,title,typ,link,m,f'=IF(F{r}="","",COUNTIF(작품!$F$2:$F${nw},F{r}))',art,f'=IF(H{r}="","",COUNTIF(작품!$D$2:$D${nw},H{r}))',URL[cat]])
ws=sheet('TASCHEN',['번호','TASCHEN 분야','책','유형','연결 사조·분야','서양 디자인사 40 사조','그 사조 우리 이미지 수','우리 DB 작가명','그 작가 우리 이미지 수','분야 페이지'],rows,[6,22,46,12,30,26,10,16,10,40],4)
for r in range(2,len(rows)+2):
    c=ws.cell(r,10); c.hyperlink=c.value; c.font=Font(name=F,size=10,color='1D4ED8',underline='single')
ws.cell(len(rows)+3,2,'TASCHEN 웹사이트 13개 분야 페이지의 첫 화면에 보이는 책을 모았어요(2026-12-17 기준). 분야마다 2~4쪽이 더 있어 전체 목록은 아니에요. 같은 책의 판형(45th Ed., XL 등)·한정판 아트 에디션은 하나로 묶었어요.').font=Font(name=F,size=9,italic=True)
r=wb['요약'].max_row+1; ws=wb['요약']
for k,v in [('TASCHEN 책 수',f"=COUNTA(TASCHEN!A2:A{len(T)+1})"),('TASCHEN 중 40 사조와 연결',f"=COUNTIF(TASCHEN!F2:F{len(T)+1},\"?*\")")]:
    r+=1; ws.cell(r,1,k).font=body; ws.cell(r,2,v).font=body
exec(open(H+'research_sheets.py').read())
wb.move_sheet('요약',-wb.index(wb['요약']))
out=R+'exports/design_agent_study.xlsx'; wb.save(out); print(out, wb.sheetnames)
