# 남은 리서치 89건 — 로컬 세션 인수인계

> **완료 (2026-12-18).** 89건 모두 Gemini 웹으로 조사해 `data/research/out/`에 저장했고, 연결망 DB와 엑셀도 다시 만들었습니다. 237건 중 남은 것은 없습니다. 아래는 기록용입니다.
> 신뢰도 낮음·보통 14건은 나중에 사람이 확인하면 좋습니다. 40개 사조(s153–s192)는 아직 Claude 작성본입니다.

이 파일은 Claude 데스크톱 앱의 **로컬 세션**이 이어받아 작업하기 위한 안내입니다.

## 규칙 (사용자 요청)
- **리서치·검색은 Gemini로 한다.** 단, Gemini **API 키나 유료 크레딧은 쓰지 않는다.** Claude 데스크톱 앱 사이드 패널의 내장 브라우저에서 사용자가 로그인한 **Gemini 웹(gemini.google.com)** 을 사용한다.
- 로그인이 필요하면 사용자에게 사이드 패널에서 직접 로그인해 달라고 요청한다. 비밀번호를 대신 입력하지 않는다.
- 사용자는 '딸깍'만 하고 싶어 한다. 질문은 최소로, 진행 상황은 짧게.
- 결과는 `data/research/out/<id>.json` 에 기존 파일과 **같은 JSON 스키마**로 저장한다. `_id`, `_query`(subjects.json의 name), `_kind`(person|topic), `_sources`(subjects.json의 sources), `_web`(Gemini가 보여 준 출처 URL), `_author: "gemini-web"` 를 넣는다.
- 스키마는 `scripts/research/run.py` 의 PERSON / TOPIC 프롬프트에 있다. 그 프롬프트를 Gemini 웹에 그대로 붙여 넣고 JSON만 답하게 하면 된다(`{mv}`, `{name}`, `{hint}`, `{src}` 는 채워서).
- 이미 있는 파일은 건너뛴다. 40개 사조(s153–s192)는 Claude가 쓴 것(`_author: claude`)이라, 시간이 남으면 Gemini 웹으로 다시 조사해 덮어써도 된다.

## 다 끝나면
```bash
python3 scripts/build_network.py data/research/out data/research/lex_out.json data/research/words_plus.json exports/design_agent_study.xlsx data/network
python3 scripts/export_for_gemini.py data/research/out data/research/lex_out.json exports/design_agent_study.xlsx data/network
python3 scripts/study/make_study.py
python3 scripts/study/recalc.py exports/design_agent_study.xlsx   # 수식 값 채우기
```
그다음 `claude/design-agent-plan` 브랜치에 커밋·푸시. 작업 일지(`scripts/study/make_study.py` 의 log)에 한 줄 추가.

## 남은 목록 (89건)

| id | 종류 | 이름 | 참고 |
|---|---|---|---|
| s097 | person | Kay Nielsen | 아르누보·아르데코 일러스트 |
| s108 | person | Albrecht Dürer | 르네상스 판화 |
| s109 | person | Andy Warhol | 팝 |
| s110 | person | David Hockney | 팝·디지털 드로잉 |
| s111 | topic | What Great Paintings Say | 명화 읽기 |
| s114 | person | HR Giger | 판타지·SF |
| s115 | topic | Murals of Tibet | 티베트 벽화 (동양) |
| s116 | person | Christo and Jeanne-Claude | 대지·설치 미술 |
| s117 | person | Ai Weiwei | 현대 미술 (동양) |
| s118 | person | Neo Rauch | 현대 회화 |
| s119 | person | Albert Oehlen | 현대 회화 |
| s120 | person | Glenn Brown | 현대 회화 |
| s121 | person | Beatriz Milhazes | 현대 회화 |
| s122 | topic | On NFTs | 디지털 아트 |
| s123 | person | Muybridge | 초기 사진 (움직임) |
| s124 | topic | America 1900 / The Alps 1900. A Portrait in Color | 포토크롬 (초기 컬러) |
| s125 | person | Edward S. Curtis | 다큐멘터리 사진 |
| s126 | person | Helmut Newton | 패션 사진 |
| s127 | person | Peter Lindbergh | 패션 사진 |
| s128 | person | Annie Leibovitz | 인물 사진 |
| s129 | person | Sebastião Salgado | 다큐멘터리 사진 |
| s130 | topic | National Geographic. Around the World in 125 Years | 다큐멘터리 사진 |
| s131 | person | Massimo Listri | 공간 사진 |
| s132 | topic | Expanding Universe. The Hubble Space Telescope | 과학 이미지 |
| s133 | topic | Portrait of a City | 도시 사진 |
| s134 | topic | Film Posters of the Russian Avant-Garde | 구성주의 |
| s135 | topic | 100 Movies of the 1920s ~ 2010s | 영화사 (시대별 미장센) |
| s136 | person | The Making of Stanley Kubrick's '2001: A Space Odyssey' | 스페이스 에이지 |
| s137 | topic | The Walt Disney Film Archives. The Animated Movies 1921–1968 | 애니메이션 일러스트 |
| s138 | topic | Film Noir | 영화 장르 미학 |
| s139 | topic | The Star Wars Archives | SF 프로덕션 디자인 |
| s140 | topic | All-American Ads of the 70s / 80s / 90s / 2000s | 광고 그래픽 (팝·레트로) |
| s141 | topic | The Art of Pin-up | 일러스트 (미드센추리) |
| s142 | topic | TATTOO. Henk Schiffmacher's Private Collection / 1000 Tattoos | 타투 그래픽 |
| s143 | person | Jamie Hewlett | 팝 일러스트 |
| s144 | topic | Masterpieces of Fantasy Art | 판타지 일러스트 |
| s145 | person | Issey Miyake | 패션 (일본·소재 기술) |
| s146 | topic | Shoes A-Z. The Collection of The Museum at FIT | 패션 (신발) |
| s147 | topic | Ultimate Collector Watches | 제품 (시계) |
| s148 | topic | Menu Design in America | 그래픽 (메뉴) |
| s149 | topic | Food & Drink Infographics | 인포그래픽 |
| s150 | topic | Living in Asia / Provence / Tuscany / Mexico / Morocco / Bali | 주거 공간 스타일 |
| s151 | topic | Interiors Now! | 현대 인테리어 |
| s152 | topic | Great Escapes. The Hotel Book | 호텔 공간 |
| s193 | person | 알폰스 무하 | Alphonse Mucha 아르누보 |
| s194 | person | 툴루즈-로트레크 | Henri de Toulouse-Lautrec 후기인상주의·포스터 |
| s195 | person | 오뱅 | Aubin 계몽주의 백과전서 도판 |
| s196 | person | 마스터 P.R.K | Master P.R.K 매너리즘 장신구 도안 |
| s197 | person | 샤를 몽블롱 | Charles Monblond 모노그램 디자인 |
| s198 | person | 마크스 접이식 의자 회사 | Marks Adjustable Folding Chair Co. 산업 디자인 초기 |
| s199 | person | 허터 브라더스 | Herter Brothers 미학운동(에스테틱 무브먼트) |
| s200 | person | 나르시사 손 | Narcissa Thorne 미니어처 시대 공간 |
| s201 | person | 트란퀼로 오르시 | Tranquillo Orsi 신고전주의 무대 디자인 |
| s202 | person | 대니얼 버넘 | Daniel H. Burnham 시카고파·도시계획 |
| s203 | person | 버넘 앤드 루트 | Burnham and Root 시카고파 건축 |
| s204 | person | 월터 셜로 | Walter Shirlaw 뮌헨파 사실주의 |
| s205 | person | 데이비드 달호프 닐 | David Dalhoff Neal 뮌헨파 아카데미즘 |
| s206 | person | 존 화이트 알렉산더 | John White Alexander 토널리즘·아르누보 회화 |
| s207 | person | 재스퍼 크롭시 | Jasper Francis Cropsey 허드슨 리버 화파 |
| s208 | person | 조지 이네스 | George Inness 토널리즘 |
| s209 | person | 조지 히치콕 | George Hitchcock 외광파 사실주의 |
| s210 | person | 니콜라우스 하이델로프 | Nicolaus Heideloff 패션 플레이트 |
| s211 | person | 보카치오 삽화의 마스터 | Master of the Boccaccio Illustrations 초기 목판 삽화 |
| s212 | person | 프랑수아 외젠 루소 | François-Eugène Rousseau 자포니즘 유리공예 |
| s213 | person | 조르주 쇠라 | Georges Seurat 신인상주의(점묘법) |
| s214 | person | 클로드 모네 | Claude Monet 인상주의 |
| s215 | person | 귀스타브 카유보트 | Gustave Caillebotte 인상주의(사실적 경향) |
| s216 | person | 메리 커샛 | Mary Cassatt 인상주의 |
| s217 | person | 요하네스 페르메이르 | Johannes Vermeer 네덜란드 황금시대 |
| s218 | person | 자크-루이 다비드 | Jacques-Louis David 신고전주의 |
| s219 | person | 엘 그레코 | El Greco 매너리즘 |
| s220 | person | 구스타프 클림트 | Gustav Klimt 빈 분리파 |
| s221 | person | 존 싱어 사전트 | John Singer Sargent 사실주의 초상화 |
| s222 | person | 윌리엄 터너 | J. M. W. Turner 낭만주의 |
| s223 | person | 에드바르 뭉크 | Edvard Munch 표현주의 |
| s224 | person | 프란츠 마르크 | Franz Marc 표현주의(청기사파) |
| s225 | person | 움베르토 보초니 | Umberto Boccioni 미래주의 |
| s226 | person | 마스든 하틀리 | Marsden Hartley 미국 모더니즘·표현주의 |
| s227 | person | 아메데오 모딜리아니 | Amedeo Modigliani 에콜 드 파리 |
| s228 | person | 앙리 루소 | Henri Rousseau 소박파(나이브 아트) |
| s229 | person | 오딜롱 르동 | Odilon Redon 상징주의 |
| s230 | person | 도리이 기요마스 2세 | Torii Kiyomasu II 우키요에(도리이파) |
| s231 | person | 고바야시 기요치카 | Kobayashi Kiyochika 메이지 목판화·풍자화 |
| s232 | person | 김응원 | Kim Eung-won 문인화(묵란) |
| s233 | person | 정선 | Jeong Seon 진경산수화 |
| s234 | person | 장승업 | Jang Seung-eop 조선 말기 화원 화풍 |
| s235 | person | 정홍래 | Jeong Hong-rae 조선 후기 영모화 |
| s236 | person | 신학권 | Sin Hak-gwon 조선 후기 실경산수 |
| s237 | person | 사모제 | Sa Mo-je 조선 후기 산수화 |

## 2026-12-21 책 기록 추가
- 『한 권으로 읽는 20세기 디자인』 미술공예운동 장(10~37쪽) 사진 13장을 `data/books/20c_design_01_arts_and_crafts.json`에 요약(장별 요점, 도판 60점). 원문은 옮기지 않음.
- 책에 나온 인물 40명·단체 15곳을 subjects s238~s292로 추가하고 Gemini 웹으로 리서치(모두 출처 URL 있음).
- 메트 미술관 CC0 작품 20점을 드라이브 images 폴더와 DB 시트 141~160행, 엑셀 `작품` 탭에 추가.
- `scripts/build_network.py`가 `data/books/*.json`을 읽어 책 장 → 사조·인물·도판 연결을 만든다.
- 같은 날 아르누보 장(38~67쪽) 사진 16장도 `data/books/20c_design_02_art_nouveau.json`에 요약(절 13개, 도판 46점). 인물 44명·주제 17건을 s293~s353으로 추가하고 Gemini 웹으로 리서치(모두 출처 URL 있음).
- 아르누보 장 이미지: 클리블랜드 미술관 CC0(공개 API) 26점을 드라이브 images 폴더(`an-<번호>.jpg`)와 DB 시트 161~186행에 추가. 메트 API는 `isPublicDomain` 검색 필터가 믿을 수 없고 요청 제한(403)이 잦아서 이번엔 클리블랜드를 썼다.
- 주의: 엑셀 `작품` 탭의 원본은 `exports/design_agent_artists.xlsx`다. `make_study.py`가 이걸 읽어 study 엑셀을 새로 만들므로, 작품 행은 artists.xlsx에 추가해야 남는다. (미술공예운동 장 메트 작품 20점도 이번에 artists.xlsx에 다시 넣음. 파이프라인은 build_network → export_for_gemini → make_study → recalc 순서로 두 번 돌려야 연결망에 반영된다.)

## 2026-12-23 기계미학 장 (+아르누보 68~69쪽)
- 기계미학 장(70~97쪽) 사진 14장을 `data/books/20c_design_03_machine_aesthetic.json`에 요약(절 18개, 도판 87점). 책의 이름·연도 오류로 보이는 곳은 `book_errata`에 적음.
- 아르누보 장은 68~69쪽(가우디)까지 이어져서 기존 `20c_design_02_art_nouveau.json`에 덧붙임(38~69쪽, 도판 55점).
- 인물 73명·주제 43건을 s354~s469로 추가하고 Gemini 웹으로 리서치.
- 클리블랜드 CC0 작품 19점: 드라이브 `ma-<번호>.jpg`, DB 시트 187~205행, artists.xlsx `작품` 187~205행. 피카소(1973 사망)·실러(1965 사망)는 미국 밖에서 저작권이 남아 있을 수 있어 뺌.
- 기계미학은 40 사조에 없어서 책 파일에 `movements`(목록)를 쓰고 `build_network.py`가 이를 읽게 함.
- 엑셀 `요약`·`서양 디자인사 40`의 개수 수식이 140행까지만 세던 것을 2000행까지로 고침.

## 책 장 추가 순서 (매번 같은 방식)
1. 사진을 읽고 `data/books/20c_design_NN_<영문>.json` 작성. 책 문장은 옮기지 않고 요약. 앞 장이 이어지면 기존 파일에 덧붙임.
2. 새 인물·주제만 `subjects.json`에 추가(마지막 id 다음부터, 이름은 영문).
3. `scripts/research/gemini_web.py js`가 출력한 JS를 로그인된 Gemini 웹 탭에서 실행(6건씩 자동 전송, 한 묶음 2~4분, 탭 2~3개로 나눠도 됨) → 결과를 `gemini_web.py save`로 저장 → `_web` 링크 확인.
4. 클리블랜드 API(`openaccess-api.clevelandart.org/api/artworks/?q=&cc0=1&has_image=1`)에서 작품을 골라 드라이브 images 폴더에 올림. `create_file`에 `disableConversionToGoogleType: true`가 없으면 구글 문서로 바뀜. 시카고 미술관 API는 403으로 막힘.
5. DB 시트 images 탭 끝에 행 추가, `exports/design_agent_artists.xlsx` `작품` 탭에도 추가(study 엑셀에 직접 넣으면 사라짐).
6. `make_study.py` 작업 일지 한 줄 → build_network → export_for_gemini → make_study → recalc를 두 번.
7. 화이트보드 `elements`의 사조 막대 글자(`<사조>  N장`)를 `작품` 탭의 사조별 개수로 갱신(회색 막대가 처음 채워지면 초록으로, 설명 글의 개수도).
8. 이 파일과 CLAUDE.md의 건수를 고치고 `claude/design-agent-plan`에 커밋·푸시. PR은 만들지 않음.

## 이미지 언어 번역기 (2026-12-23, 1차)
- 페이지: https://claude.ai/artifact/69d1rc9T6MPp2r1e51pK3H (slug 29b1d69d-2d80-4a3b-b597-30553abfef24, `sample` images:true). 원본은 `app/translator/`.
- 단어 분류: 첫인상 / 색 / 형태 / 구도 / 표면 / 시대·문화 (사전 층위 23개를 6묶음으로). 묶음은 `scripts/build_translator.py`의 GROUPS에서 바꾼다.
- AI는 DB 단어를 고르기만 하고, 사조·작가는 `match.js`가 AI 없이 DB에서 찾는다.
- DB를 고친 뒤: `python3 -X utf8 scripts/build_translator.py` → `node scripts/eval_translator.js` → `lexicon.json`·`docs.json`을 다시 올림.
- 첫 측정: 1위 적중 74%, 5위 안 94%, 사조별 평균(5위 안) 52%. 자료가 적은 사조(옵아트, 사이키델리아, 해체주의, 유선형, 뉴웨이브 타이포그래피)는 못 찾음.

### 번역기 2차 (2026-12-24)
- 결과 화면: 여섯 묶음 단어 → 유사 계보(썸네일·일치도·작가·작품·자세히 보기) → 피드백(단어 골라 이미지와 함께 추가).
- 일치도 = 점수 ÷ 0.5(아주 잘 맞을 때의 점수). 확률이 아니라 DB 자료와 닮은 정도.
- 계보 보드 40개: `app/translator/lineage.json`(s153~s192 원고에서 자동 생성), 이미지와 저작자·라이선스는 `app/translator/lineage/images.json`. 팝·뉴웨이브 타이포그래피는 쓸 수 있는 공개 이미지가 없어 대표 색으로 표시.
- 피드백 저장: 페이지 db `feedback/{id}` + assets(이미지). 단어마다 층위·뜻·반대말, 이미지마다 색·묘사·고른 계보·맞음/틀림 표시를 남김. 추가한 단어는 다음 번역의 사전에, 계보를 고른 이미지는 그 계보의 비교 자료에 바로 들어감.
- "피드백 DB에 반영해줘"라고 하면: `db_list`(slug 위와 같음, collection `feedback`, as_file) → `python3 -X utf8 scripts/import_feedback.py <파일>` → 빌드 순서 두 번 → 커밋. 저장소가 공개라 올린 이미지는 옮기지 않음.
- 1950년대 이후 주요 작가 대부분이 리서치에 없음(보드 주요 작가 198명 중 64명만 자료 있음). 다음 리서치 1순위.
