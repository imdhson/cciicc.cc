<p align="center">
  <img src="wwwfiles/assets/brand/logo-mint.png" alt="cciicc logo" height="64">
</p>

# 실시간 파일, 의견 공유 플랫폼 | cciicc

## 소개

cciicc는 로그인 없이 3초 만에 공간을 만들고, 짧은 코드(`cciicc.cc/a123`)와 QR 코드로 다수의 참여자와 자료·의견을 실시간 동기화하는 웹 플랫폼입니다. 강의실, 세미나, 회의실에서 공통의 자료를 보며 소통할 때 최적화되어 있습니다.

## 주요 기능

- **실시간 멀티미디어 자료 동기화**: PDF(페이지 동기화·키보드 탐색·확대/축소), 이미지(확대/축소), 동영상·오디오(재생/일시정지/탐색 실시간 동기화 + 자동재생 차단 복구), 텍스트·공지·링크(안전한 마크다운·자동 링크 렌더링)
- **프레젠테이션 집중 미니멀 UI**: 화면 최대화 뷰어, 라이트/다크 모드(`color-scheme` & 수동 전환), 전체화면, 호스트 드래그 앤 드롭 업로드(최대 300MB, 진행률 표시)
- **게스트 자유 열람 & 동기화 토글**: 게스트가 호스트 화면을 자동 추적하거나 잠시 끄고 자유롭게 이전 페이지를 본 뒤 다시 호스트 화면으로 복귀 가능
- **실시간 채팅 & 이모지 반응**: 접이식 전체 채팅 기록 패널(닉네임·HOST 배지·시각 표시, 한글 IME 안전 입력), 플로팅 자막 ON/OFF 토글, 실시간 이모지 리액션
- **실시간 접속자 수 & 자동 재연결**: LIVE 참여자 수 표시 및 WebSocket Keepalive·자동 재연결
- **호스트 공간 관리**: 선택적 입장 비밀번호(PIN), 기록 내보내기(Markdown / TXT / JSON), 공간 즉시 종료 및 1시간 유휴 시 자동 영구 파기

## 설치 및 실행

### 1. 요구 사항
- Go 1.21 이상 (권장 1.23+)

### 2. 환경 변수 설정

| 변수명 | 설명 | 기본값 |
|---|---|---|
| `BASE_URL` | **(필수)** 서비스 외부 접속 URL (예: `https://cciicc.cc`, `http://localhost:8000`) | - |
| `PORT` | HTTP 리슨 포트 | `80` |
| `SSL_PORT` | HTTPS 리슨 포트 (`ENABLE_TLS=true`일 때) | `443` |
| `ENABLE_TLS` | Go 서버에서 직접 TLS 종료 여부 (Caddy/Nginx 리버스 프록시 사용 시 `false`) | `false` |
| `TLS_CERT` / `TLS_KEY` | 직접 TLS 종료 시 인증서/키 경로 | `certkey` / `key` |
| `CSRF_AUTH_KEY` | 32바이트 CSRF 서명 키 (미설정 시 `.csrf_key` 자동 생성·유지) | 자동 생성 |
| `CSRF_TRUSTED_ORIGIN` | 추가 허용 Origin 호스트 (쉼표 구분, `BASE_URL` 호스트는 자동 포함) | - |
| `MAX_UPLOAD_MB` | 최대 파일 업로드 크기 (MB, 1~1024) | `300` |

### 3. 실행
```bash
export BASE_URL="http://localhost:8000"
export PORT="8000"
go run main.go
```
또는 `./run.sh` (Linux/macOS), `.\run.ps1` (Windows)를 사용하세요.

## 라이선스

이 프로젝트는 [MIT license](LICENSE.md) 하에 배포됩니다.

### 오픈소스 의존성
- [go-qrcode](https://github.com/skip2/go-qrcode) (MIT)
- [gorilla/websocket](https://github.com/gorilla/websocket) (BSD-2-Clause)
- [gorilla/csrf](https://github.com/gorilla/csrf) (BSD-3-Clause)
- [gorilla/securecookie](https://github.com/gorilla/securecookie) (BSD-3-Clause)
- [pdf.js](https://github.com/mozilla/pdf.js) (Apache-2.0)

## 연락처

- 개발자: 손동휘 (`mail@imdhson.com`, GitHub: [@imdhson](https://github.com/imdhson))
