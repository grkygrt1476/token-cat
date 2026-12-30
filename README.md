<p align="center"><img src="docs/icon.png" width="96" alt="TokenCat"></p>
<h1 align="center">토큰캣 · TokenCat</h1>
<p align="center">작업 표시줄에서 AI 구독 한도를 지켜보는 고양이<br><b>한국어</b> · <a href="docs/README.en.md">English</a></p>

## 설치

시작 메뉴에서 **PowerShell**을 열고, 아래를 복사해서 붙여넣고 Enter.

```powershell
irm https://raw.githubusercontent.com/grkygrt1476/token-cat/main/install.ps1 | iex
```

끝입니다. 작업 표시줄에 고양이가 나타납니다. 윈도우 10, 11에서 됩니다.

![미리보기](docs/preview.png)

## 쓰는 법

- **링을 누르면** 자세한 한도가 나옵니다. 처음에는 여기서 [연결]을 누르세요.
- **오른쪽 클릭**하면 볼 AI 고르기, 위치, 모양, 언어를 바꿀 수 있습니다.
- **끌어내면** 작은 창이 됩니다. 양옆을 끌어 넓힙니다.
- **고양이를 누르면** GPT나 Claude에게 받은 내 도트 그림으로 바꿀 수 있습니다.
- 새 버전이 나오면 작은 **NEW**가 뜹니다. 지울 때는 윈도우 설정의 [설치된 앱]에서 제거합니다.

| 자동으로 읽음 | 복사해서 넣음 |
|---|---|
| Claude, Codex(GPT), Gemini, GitHub Copilot, Grok | Perplexity, 예전 Cursor 요금제, 직접 추가 |

<details>
<summary>자동으로 읽는 방법</summary>

각 회사의 공식 프로그램에 물어봅니다. 없으면 [연결]을 누를 때 설치할지 묻습니다.

- Gemini는 Antigravity CLI(1.5.22 이상)의 한도입니다.
- Grok은 공개 문서에 없는 기능으로 읽어서, Grok이 업데이트되면 안 될 수 있습니다. 새 Cursor(Grok Build) 요금제도 같은 한도를 씁니다.
- Perplexity와 예전 Cursor 요금제는 읽는 공식 방법을 찾지 못했습니다. 사용량 페이지를 전체 복사해서 넣거나 막대를 눌러 맞춥니다.
</details>

<details>
<summary>개인정보와 안전</summary>

- 비밀번호, 쿠키, 로그인 정보를 읽거나 저장하지 않습니다. 로그인은 각 회사의 공식 프로그램과 브라우저에서만 합니다.
- 사용량을 어디로도 보내지 않습니다. 직접 여는 인터넷 주소는 새 버전을 확인하는 깃허브뿐이고, 메뉴에서 끌 수 있습니다.
- 설치 명령어는 깃허브의 SHA-256과 맞는 파일만 설치합니다. 하는 일은 [install.ps1](install.ps1)에 모두 있습니다.
- 설정은 `%APPDATA%\TokenCat`에 있습니다.
- 회사 컴퓨터에서 관리자가 막아 둔 경우에는 관리자에게 문의하세요.
</details>

<details>
<summary>직접 받거나 고쳐 쓰기</summary>

- 파일로 받으려면 [Releases](../../releases/latest)의 `TokenCat.exe`를 더블 클릭합니다. 서명이 없는 개인 프로그램이라 "Windows의 PC 보호" 창이 뜰 수 있습니다. 여기서 받은 파일이 맞으면 [추가 정보] - [실행]을 누릅니다.
- 만들기: `go -C src build -ldflags "-H windowsgui -s -w" -o TokenCat.exe .` (Go만 있으면 됩니다)
- 포크해서 `v1.8` 같은 태그를 올리면 깃허브가 빌드해 릴리스를 만들고, 그 프로그램은 그 포크의 새 버전을 따라갑니다.
- 기본 그림은 `src/pets/cat.txt`, 영어 문구는 `src/words.go`, 서비스 목록은 `src/model.go`에 있습니다.
</details>

---

[MIT 라이선스](LICENSE) · 누구나 무료로 쓰고, 고치고, 나눠 줄 수 있습니다. OpenAI, Anthropic, Google, GitHub, xAI, Perplexity와 관계없는 개인 프로젝트이고, 이름은 각 회사의 상표입니다.
