# Duet Quick (Windows, exe)

어느 화면에서든 `Ctrl+Alt+D` 한 번으로 볼륨창처럼 작은 입력창을 띄워 Claude Duet에 메시지를 보냅니다.
API 키나 로그인 정보는 쓰지 않고, 이미 로그인된 Duet 창에 붙여넣어 보냅니다. 설치할 프로그램 없이 exe 하나로 실행됩니다.

## 사용 (한 번만 준비)
1. Chrome(또는 Edge)으로 https://claude.ai/duet 접속 → 메뉴 → *페이지를 앱으로 설치*(Chrome: 저장 및 공유 → 페이지를 앱으로 설치; Edge: 앱 → 이 사이트를 앱으로 설치) → 로그인해 두기. Duet 창이 없으면 프로그램이 Chrome → Edge 순서로 알아서 앱 창을 엽니다.
2. `duet-quick.exe` 더블클릭. 작업표시줄 트레이(숨겨진 아이콘)에 아이콘이 생깁니다.
3. 자동 시작: `Win+R` → `shell:startup` 폴더에 `duet-quick.exe` 바로가기를 넣으세요.

## 작업 표시줄에 Duet 고정하기 (Duet 아이콘 유지)
Duet Quick이 실행 중이면 열려 있는 Duet 창에 "Claude Duet"이라는 별도 작업 표시줄 정체성을 2초마다 붙여 줍니다.
그래서 Duet 창을 그대로 *작업 표시줄에 고정*하면 Chrome이 아니라 Claude Duet으로 고정되고, 눌렀을 때 Duet 창이 열립니다.
(이미 Chrome 모양으로 고정된 아이콘은 먼저 *작업 표시줄에서 제거* 후, Duet 창을 연 상태에서 다시 고정하세요.)

그래도 Chrome 아이콘이 되면 아래 방법을 쓰세요.
프로그램이 자동으로 연 Duet 창을 그대로 고정하면 Chrome 아이콘으로 바뀝니다(Chrome이 그 창을 자기 창으로 취급).
한 번만 아래처럼 Duet 앱 바로가기를 만들어 두세요.
1. 지금 고정된 Chrome 모양 아이콘은 *작업 표시줄에서 제거*
2. Chrome에서 https://claude.ai/duet 열기 → 메뉴(⋮) → *전송, 저장, 공유* → *바로가기 만들기…*
3. 이름을 `Claude Duet`로 하고 *창으로 열기* 체크 → 만들기
4. 바탕 화면(또는 시작 메뉴)의 `Claude Duet` 아이콘을 실행 → 작업 표시줄 아이콘 우클릭 → *작업 표시줄에 고정*

이후 Duet Quick은 Duet 창이 없을 때 이 바로가기를 찾아 엽니다(이름에 "Duet"이 들어간 바로가기를 시작 메뉴·바탕 화면에서 자동으로 찾음).
다른 위치에 두었다면 `duet-quick.ini`에 `app_shortcut=C:\경로\Claude Duet.lnk`로 지정하세요.

## 조작
- `Ctrl+Alt+D` (또는 트레이 아이콘 왼쪽 클릭): 오른쪽 아래에 입력창
- `Enter` 전송 · `Shift+Enter` 줄바꿈 · `Esc` 취소
- 전송하면 Duet 창에 붙여넣고 보낸 뒤 하던 창으로 돌아옵니다. 답변은 Duet 창에서 보세요.
- 종료: 트레이 아이콘 우클릭 → 종료

## 버튼
- 좌측 상단 로고 클릭: Chrome에서 claude.ai 새 대화 열기
- 우측 상단 톱니: 연결된 Claude 계정 확인(Chrome에서 claude.ai 설정 페이지 열기), 설정 파일 열기
- 메시지는 Chrome/Edge에서 열린 Duet 창(claude.ai/duet)으로만 보냅니다. Claude 데스크톱 앱 창은 건너뜁니다.

## 설정
`duet-quick.exe`와 같은 폴더에 `duet-quick.ini`를 두면 단축키, 입력칸 클릭 위치 등을 바꿀 수 있습니다(파일 안 주석 참고).
- 글이 입력칸에 안 들어가면 `click_y_up` 조정 또는 `click_input=0`
- Firefox 등 Chrome/Edge가 아닌 브라우저로 연 창은 찾지 못합니다.
- Duet 창을 못 찾으면 `title_match`를 실제 창 제목 글자로
- 창 투명도는 `opacity=90`(100=불투명, 낮을수록 투명). 기본은 흰색(`theme=light`). 어두운 유리 테마는 `theme=dark`, Windows 설정을 따르려면 `theme=auto`

## 디자인
살짝 반투명한 흰 둥근 창(가장자리 음영), Claude 주황 포인트, 보내기 버튼과 닫기(×) 버튼. 영문·숫자는 Poppins(프로그램에 내장, 설치 불필요), 한글은 맑은 고딕. 위쪽 머리 부분을 끌면 창을 옮길 수 있습니다.

## 참고
- Windows SmartScreen이 "알 수 없는 게시자"라고 경고하면 *추가 정보 → 실행*을 누르세요(서명되지 않은 exe라서 나옵니다).
- Duet 화면을 자동 조작하는 방식이라 Duet UI가 바뀌면 `.ini` 값을 다시 맞춰야 할 수 있습니다.
- 소스: `src/` (Go). 다시 빌드: `GOOS=windows GOARCH=amd64 go build -ldflags "-H=windowsgui -s -w" -o ../duet-quick.exe .`

