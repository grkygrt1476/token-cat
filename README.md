<p align="center"><img src="docs/icon.png" width="112" alt="TokenCat"></p>
<h1 align="center">토큰캣 · TokenCat</h1>
<p align="center">작업 표시줄에서 AI 구독 한도를 지켜보는 고양이<br><b>한국어</b> · <a href="README.en.md">English</a></p>

![미리보기](docs/preview.png)

Claude, Codex(GPT), Gemini, Copilot, Grok 등의 남은 한도와 CPU·GPU·RAM을 윈도우 작업 표시줄에서 바로 보여 줍니다. 파일 하나짜리 프로그램이고, 화면은 한국어와 영어를 지원합니다.

## 설치

시작 메뉴에서 PowerShell을 열고 이 한 줄을 붙여넣습니다. 관리자 권한은 필요 없습니다.

```powershell
irm https://raw.githubusercontent.com/grkygrt1476/token-cat/main/install.ps1 | iex
```

최신 버전을 받아 깃허브의 SHA-256과 맞는지 확인하고, 내 프로그램 폴더에 넣어 켭니다. 다시 실행하면 최신으로 바뀝니다. 하는 일은 [install.ps1](install.ps1)에 모두 적혀 있습니다.

직접 받으려면 [Releases](../../releases/latest)에서 `TokenCat.exe`를 받아 더블 클릭합니다. 서명이 없는 개인 프로그램이라 "Windows의 PC 보호" 창이 뜰 수 있습니다. 이 페이지에서 받은 파일이 맞으면 [추가 정보] - [실행]을 누릅니다.

새 버전이 나오면 작은 NEW가 뜹니다. 누르면 바뀐 내용을 보고 업데이트하거나 이전 버전으로 되돌릴 수 있습니다.

지우려면 윈도우 설정의 [앱] - [설치된 앱]에서 TokenCat을 제거합니다. 설정은 `%APPDATA%\TokenCat`에 남습니다.

회사 컴퓨터에서 관리자가 막아 둔 경우에는 관리자에게 문의하세요.

## 보여 주는 것

처음에는 GPT와 Claude만 보입니다. 나머지는 오른쪽 클릭 - [여기에 보일 것]에서 켭니다.

| 서비스 | 읽는 방법 |
|---|---|
| Codex (GPT) | 자동. Codex CLI에 물어봅니다 |
| Claude | 자동. Claude Code에 물어봅니다 |
| Gemini | 자동. Antigravity CLI(1.5.22 이상)의 한도입니다 |
| GitHub Copilot | 자동. Copilot CLI에 물어봅니다 |
| Grok | 자동. 공개 문서에 없는 기능으로 읽어서, Grok이 업데이트되면 안 될 수 있습니다. 새 Cursor(Grok Build) 요금제도 같은 한도를 씁니다 |
| Perplexity, 예전 Cursor 요금제 | 읽는 공식 방법을 찾지 못했습니다. 사용량 페이지를 전체 복사해서 넣거나 막대를 눌러 맞춥니다 |
| 직접 추가 | 이름과 주소를 정하고 위와 같은 방법으로 넣습니다 |

작업 표시줄에서 떼어내면 작은 창이 됩니다. 양옆을 끌어 넓히고, 모니터 모양 버튼으로 CPU·GPU·RAM을 숨깁니다.

## 내 도트 그림 넣기

![고양이](docs/cat.gif)

1. 고양이를 누르고 [GPT·Claude에게 줄 지시문 복사]를 누릅니다. 같은 글이 [pets/prompt.txt](pets/prompt.txt)에 있습니다.
2. GPT나 Claude에 붙여넣고, 원하는 그림을 적어 보냅니다.
3. 받은 글을 복사하고 [받은 그림 넣기]를 누릅니다.

그림은 이 컴퓨터의 `%APPDATA%\TokenCat\pets`에만 저장됩니다. 형식은 [pets/cat.txt](pets/cat.txt)를 보세요.

## 개인정보

- 비밀번호, 쿠키, 로그인 정보를 읽거나 저장하지 않습니다. 로그인은 각 회사의 공식 프로그램과 브라우저에서만 합니다.
- 사용량을 어디로도 보내지 않습니다. 이 프로그램이 직접 여는 인터넷 주소는 새 버전을 확인하고 받는 깃허브뿐이고, 메뉴에서 끌 수 있습니다.
- 설정과 최근 3일의 한도 기록은 `%APPDATA%\TokenCat`에 있습니다. 지우려면 프로그램을 끝내고 이 폴더와 exe를 지웁니다.

## 고쳐 쓰기

Go만 있으면 됩니다.

```powershell
go build -ldflags "-H windowsgui -s -w" -o TokenCat.exe .
```

- 포크해서 `v1.8` 같은 태그를 올리면 깃허브가 자동으로 빌드해 릴리스를 만듭니다. 그렇게 만든 프로그램은 원본이 아니라 그 포크의 새 버전을 따라갑니다.
- 받은 파일은 깃허브가 계산한 SHA-256과 맞을 때만 씁니다. 새 버전이 켜지지 않으면 원래 버전으로 돌아옵니다.
- 기본 그림은 `pets/cat.txt`, 영어 문구는 `words.go`, 서비스 목록은 `model.go`의 `newServices`에 있습니다.
- 스토어용 묶음은 Actions의 `store package`로 만듭니다.

OpenAI, Anthropic, Google, GitHub, xAI, Perplexity와 관계없는 개인 프로젝트입니다. 이름은 각 회사의 상표입니다.

[MIT 라이선스](LICENSE): 누구나 무료로 쓰고, 고치고, 나눠 줄 수 있습니다. 라이선스 문구만 함께 남겨 주세요.
