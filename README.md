<p align="center"><img src="docs/icon.png" width="96" alt="TokenCat"></p>
<h1 align="center">토큰캣 · TokenCat</h1>
<p align="center">AI 구독 사용량 대시보드 with 고양이</p>
<p align="center"><b>한국어</b> · <a href="docs/README.en.md">English</a></p>
<p align="center">
<a href="https://github.com/grkygrt1476/token-cat/releases/latest"><img src="https://img.shields.io/github/v/release/grkygrt1476/token-cat?label=release" alt="Release"></a>
<img src="https://img.shields.io/badge/Windows-10%20%7C%2011-0078D4" alt="Windows 10 | 11">
<img src="https://img.shields.io/badge/macOS-13%2B-555555" alt="macOS 13+">
<a href="LICENSE"><img src="https://img.shields.io/badge/license-PolyForm%20Shield-blue" alt="PolyForm Shield License 1.0.0"></a>
</p>

![토큰캣 미리보기](docs/preview.png)

## 주요 기능

- **AI 사용량 모니터링**: Claude, Codex(GPT), Gemini, GitHub Copilot, Grok의 한도와 리셋 시간을 자동으로 표시합니다.
- **추세 알림**: 사용량이 80%, 95%에 도달하거나 리셋 전에 소진될 것 같으면 고양이가 말풍선으로 알려 줍니다.
- **소식 알림**: 한도 리셋이나 요금제 변경 같은 소식을 고양이가 말풍선으로 귀띔해 줍니다. 공식 발표는 "소식", 확인되지 않은 이야기는 "소문"으로 구분하며, 클릭하면 출처가 열립니다.
- **계정 · 요금제 표시**: 연결된 계정과 구독 요금제를 링 아래에 표시하며, 클릭 한 번으로 가릴 수 있습니다.
- **시스템 모니터링**: CPU, RAM, GPU 사용률을 함께 표시합니다. GPU는 NVIDIA, AMD, Intel, Apple Silicon을 지원합니다.
- **작업 표시줄 · 메뉴 막대 · 창 모드**: Windows에서는 작업 표시줄, Mac에서는 메뉴 막대에 표시되며 창으로 분리할 수 있습니다.
- **캐릭터 커스터마이징**: 기본 고양이 대신 AI로 만든 픽셀 아트 캐릭터를 적용할 수 있습니다. 가끔 말풍선으로 한마디씩 하며, 대사는 직접 추가하거나 끌 수 있습니다.
- **다중 모니터, 라이트/다크 모드, 한국어/영어**를 지원합니다.

## 설치

### Windows 10 / 11

**[TokenCat.exe 다운로드](https://github.com/grkygrt1476/token-cat/releases/latest/download/TokenCat.exe)** 후 더블클릭하면 설치됩니다.

"Windows의 PC 보호" 창이 표시되면 **추가 정보 > 실행**을 선택하세요. 아직 코드 서명이 없어 표시되는 안내입니다.

<details>
<summary>경고 없이 명령어로 설치</summary>

`Windows 키 + R`을 누르고 아래 명령어를 붙여넣은 뒤 Enter 키를 누르세요. PowerShell에서도 실행할 수 있습니다.

```powershell
powershell -c "irm https://raw.githubusercontent.com/grkygrt1476/token-cat/main/install.ps1 | iex"
```
</details>

제거: Windows 설정 > **설치된 앱**

### macOS 13 이상 (베타)

터미널에서 아래 명령어를 실행하세요. Apple Silicon과 Intel을 모두 지원합니다.

```bash
curl -fsSL https://raw.githubusercontent.com/grkygrt1476/token-cat/main/install.sh | bash
```

제거: 응용 프로그램 폴더의 TokenCat을 휴지통으로 이동

## 사용법

| 동작 | 기능 |
|---|---|
| 링 클릭 | 상세 사용량 확인, 계정 연결 |
| **+** 버튼 | 서비스 추가 및 제거 |
| 우클릭 | 설정 (표시 항목, 레이아웃, 보기 방식, 언어 등) |
| 드래그 | 위치 이동, 창으로 분리 (Mac은 대시보드의 분리 버튼) |
| CPU·RAM에 마우스를 올린 뒤 **×** 클릭 | 시스템 정보 숨기기 (Mac은 우클릭 메뉴) |
| 계정 옆 **×** 클릭 | 계정 정보 가리기 (막대를 클릭하면 다시 표시) |
| 겹쳐진 말풍선 클릭 | 펼쳐 보기 |
| 시간대별 칸에 마우스 올리기 | 해당 시간의 사용량 확인 (창 모드) |
| 캐릭터 클릭 | 캐릭터 변경, 대사 추가 |

새 버전이 출시되면 캐릭터가 말풍선으로 알려 줍니다. 버전 기록에서 업데이트하거나 이전 버전으로 복원할 수 있습니다.

## 지원 서비스

| 서비스 | 연동 방식 |
|---|---|
| Claude | 자동 (Claude Code) 또는 직접 입력 |
| Codex (GPT) | 자동 (Codex CLI) 또는 직접 입력 |
| Gemini | 자동 (Antigravity CLI 1.5.22 이상) |
| GitHub Copilot | 자동 (GitHub Copilot CLI) |
| GitHub Actions 사용량 | 자동 (GitHub CLI) |
| Grok, 새 Cursor 요금제 | 자동 (Grok Build) |
| Perplexity, 기존 Cursor 요금제, 기타 서비스 | 직접 입력 |

자동 연동에는 각 서비스의 공식 프로그램이 필요합니다. 설치되어 있지 않으면 **연결** 버튼을 눌러 설치할 수 있습니다. Claude나 ChatGPT(Codex) 데스크톱 앱이 있으면 앱에 포함된 프로그램을 사용하며, 로그인이 한 번 필요할 수 있습니다.

Claude와 Codex는 설치하지 않아도 쓸 수 있습니다. 대시보드에서 **설치 없이 사용**을 누르고, 사용량 페이지를 전체 복사한 뒤 붙여넣기 버튼을 누르세요. 이 방식은 자동으로 갱신되지 않습니다.

GitHub Actions는 비공개 레포에서 쓴 양을 개인 요금제(Free, Pro)의 월간 제공량과 비교해 표시합니다. 공개 레포는 무료라 포함하지 않습니다. 사용량을 읽으려면 GitHub CLI에 `user` 권한이 필요하며, **연결**을 누르면 브라우저에서 승인할 수 있습니다.

> Grok은 문서화되지 않은 기능을 사용하므로 Grok 업데이트 후 동작하지 않을 수 있습니다.

## 개인정보 보호

- 비밀번호, 쿠키, 로그인 토큰을 읽거나 저장하지 않습니다. 로그인은 각 서비스의 공식 프로그램과 브라우저에서 진행됩니다.
- 계정 이름과 요금제는 각 공식 프로그램에서 받아 화면에만 표시하고 저장하지 않습니다.
- 사용량 데이터를 외부로 전송하지 않습니다. 앱이 직접 접속하는 주소는 업데이트와 소식([docs/news.json](docs/news.json))을 확인하는 GitHub뿐이며, 우클릭 메뉴에서 각각 끌 수 있습니다.
- 설치 스크립트는 GitHub에 등록된 SHA-256과 일치하는 파일만 설치합니다. ([install.ps1](install.ps1), [install.sh](install.sh))
- 설정은 `%APPDATA%\TokenCat`(Windows), `~/Library/Application Support/TokenCat`(Mac)에 저장됩니다.

<details>
<summary><b>수동 설치</b></summary>

**Windows**: 이전 버전은 [Releases](../../releases)에서 받을 수 있습니다. 회사 PC에서 차단되는 경우 관리자에게 문의하세요.

**Mac**: Apple 공증을 받지 않은 앱이라, 브라우저로 받으면 실행이 차단될 수 있습니다. 위의 터미널 명령어로 설치하는 것을 권장합니다.
</details>

<details>
<summary><b>빌드 및 개발</b></summary>

Go만 있으면 빌드할 수 있으며, 외부 라이브러리를 사용하지 않습니다.

```
go -C src test .
go -C src build -ldflags "-H windowsgui -s -w" -o TokenCat.exe .   # Windows
./tools/mac/build.sh                                               # Mac (Xcode 명령어 도구 필요)
```

- 서비스 목록: `src/model.go` / 영어 문구: `src/words.go` / 기본 캐릭터: `src/pets/cat.txt` / 대사: `src/pets/lines.txt` / 소식: `docs/news.json`
- 포크한 저장소에 `v1.9`와 같은 태그를 푸시하면 릴리스가 자동으로 생성됩니다. 해당 빌드는 포크한 저장소의 업데이트를 따릅니다. 공개 배포할 수 있는 범위는 [라이선스](#라이선스)를 확인하세요.
</details>

## 라이선스

[PolyForm Shield 1.0.0](LICENSE)

개인과 회사 모두 무료로 사용하고 수정할 수 있습니다. 단, 토큰캣과 경쟁하는 제품을 제공하는 데에는 무료 제품이라도 사용할 수 없습니다. 정확한 조건은 라이선스 원문을 따릅니다. 1.7 버전과 라이선스 변경 전에 공개된 코드에는 MIT 라이선스가 그대로 적용됩니다.

Required Notice: Copyright 2026 grkygrt1476 (https://github.com/grkygrt1476/token-cat)

OpenAI, Anthropic, Google, GitHub, xAI, Perplexity, Cursor와 관련 없는 개인 프로젝트입니다. 각 서비스의 이름은 해당 회사의 상표입니다.

## 문의

버그 신고, 기능 제안, 그 밖의 문의: [grkygrt1476@gmail.com](mailto:grkygrt1476@gmail.com)
