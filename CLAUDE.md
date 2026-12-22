# Design Agent — Claude 작업 규칙

- 사용자는 한국어로 대화한다. 답도 한국어로, 짧고 쉽게.
- 브랜치: `claude/design-agent-plan` 에 커밋·푸시. PR은 요청할 때만.
- **검색·리서치는 Gemini로 한다. Gemini API 키·유료 크레딧은 쓰지 않는다.** 데스크톱 앱 사이드 패널 내장 브라우저에서 사용자가 로그인한 Gemini 웹을 쓴다. 로그인은 사용자가 직접 한다.
- API 키·비밀번호를 파일이나 커밋에 넣지 않는다.
- 리서치 469건 완료(2026-12-23, 책 기계미학 장까지). 기록: `data/research/HANDOFF.md`. 책 노트: `data/books/`.
- 책 사진을 받으면 HANDOFF.md의 "책 장 추가 순서"대로 끝까지 진행한다.
- 연결망 DB 구조: `data/network/README.md`.
