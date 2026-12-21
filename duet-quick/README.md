# Duet Quick (Windows, exe)

어느 화면에서든 `Ctrl+Alt+D` 한 번으로 볼륨창처럼 작은 입력창을 띄워 Claude Duet에 메시지를 보냅니다.
API 키나 로그인 정보는 쓰지 않고, 이미 로그인된 Duet 창에 붙여넣어 보냅니다. 설치할 프로그램 없이 exe 하나로 실행됩니다.

## 사용 (한 번만 준비)
1. Chrome(또는 Edge)으로 https://claude.ai/duet 접속 → 메뉴 → *페이지를 앱으로 설치*(Chrome: 저장 및 공유 → 페이지를 앱으로 설치; Edge: 앱 → 이 사이트를 앱으로 설치) → 로그인해 두기. Duet 창이 없으면 프로그램이 Chrome → Edge 순서로 알아서 앱 창을 엽니다.
2. `duet-quick.exe` 더블클릭. 작업표시줄 트레이(숨겨진 아이콘)에 아이콘이 생깁니다.
3. 자동 시작: `Win+R` → `shell:startup` 폴더에 `duet-quick.exe` 바로가기를 넣으세요.

## 조작
- `Ctrl+Alt+D` (또는 트레이 아이콘 왼쪽 클릭): 오른쪽 아래에 입력창
- `Enter` 전송 · `Shift+Enter` 줄바꿈 · `Esc` 취소
- 전송하면 Duet 창에 붙여넣고 보낸 뒤 하던 창으로 돌아옵니다. 답변은 Duet 창에서 보세요.
- 종료: 트레이 아이콘 우클릭 → 종료

## 디자인
둥근 모서리, 반투명 유리(아크릴) 배경, Claude 주황 포인트(입력칸 테두리·보내기 버튼·제목)입니다. 보내기 버튼(↑)을 클릭해도 전송됩니다.
- Windows 11에서 가장 자연스럽고, Windows 10에서는 둥근 모서리를 직접 잘라서 표현합니다.
- 유리 효과가 어색하면 `duet-quick.ini`에서 `glass=0`, 색을 바꾸려면 `accent=RRGGBB`.

## 설정
`duet-quick.exe`와 같은 폴더에 `duet-quick.ini`를 두면 단축키, 입력칸 클릭 위치 등을 바꿀 수 있습니다(파일 안 주석 참고).
- 글이 입력칸에 안 들어가면 `click_y_up` 조정 또는 `click_input=0`
- Firefox 등 Chrome/Edge가 아닌 브라우저로 연 창은 찾지 못합니다.
- Duet 창을 못 찾으면 `title_match`를 실제 창 제목 글자로

## 참고
- Windows SmartScreen이 "알 수 없는 게시자"라고 경고하면 *추가 정보 → 실행*을 누르세요(서명되지 않은 exe라서 나옵니다).
- Duet 화면을 자동 조작하는 방식이라 Duet UI가 바뀌면 `.ini` 값을 다시 맞춰야 할 수 있습니다.
- 소스: `src/main.go` (Go). 다시 빌드: `GOOS=windows GOARCH=amd64 go build -ldflags "-H=windowsgui -s -w" -o duet-quick.exe .`
- `duet-quick.ahk`는 이전 AutoHotkey 버전입니다(exe를 쓰면 필요 없음).
