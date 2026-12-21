# Duet Quick (Windows)

어느 화면에서든 단축키 한 번으로 볼륨창처럼 작은 입력창을 띄워 Claude Duet에 메시지를 보냅니다.
API 키나 로그인 정보는 쓰지 않고, 이미 로그인된 Duet 창에 붙여넣어 보냅니다.

## 설치 (한 번만)
1. **Duet을 앱 창으로 만들기**: Edge로 https://claude.ai/duet 접속 → `···` 메뉴 → 앱 → *이 사이트를 앱으로 설치*.
   (Chrome은 메뉴 → 저장 및 공유 → *페이지를 앱으로 설치*.) 설치 후 로그인해 두세요.
2. **AutoHotkey v2 설치**: https://www.autohotkey.com 에서 v2 설치.
3. `duet-quick.ahk` 를 더블클릭해서 실행.
4. 윈도우 시작 시 자동 실행하려면 `Win+R` → `shell:startup` 폴더에 `duet-quick.ahk` 바로가기를 넣으세요.

## 사용
- `Ctrl+Alt+D` → 입력창이 오른쪽 아래에 뜸 → 글 입력 → `Enter` 전송 (`Shift+Enter` 줄바꿈, `Esc` 취소)
- 전송 후 하던 창으로 자동으로 돌아옵니다. 답변은 Duet 창에서 확인하세요.

## 안 맞을 때
스크립트 맨 위 설정만 고치면 됩니다.
- 메시지가 입력칸에 안 들어가면: `CLICK_Y_UP` 값을 조정(입력칸이 창 아래에서 얼마나 위에 있는지)하거나 `CLICK_INPUT := false` 로 바꾸고 Duet이 입력칸에 자동 포커스되는지 확인.
- "Duet 창을 찾지 못함"이 뜨면: Duet 창 제목에 "Duet"이 들어 있는지 확인(`TITLE_MATCH`), Edge/Chrome 외 브라우저면 `BROWSER_EXES`에 추가.
- 새로 열 때 전송이 너무 빠르면 `LOAD_WAIT_MS` 를 늘리세요.

## 주의
Duet 화면을 자동 조작하는 방식이라 Duet UI가 바뀌면 설정을 다시 맞춰야 할 수 있습니다.
