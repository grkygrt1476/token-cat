<p align="center"><img src="icon.png" width="96" alt="TokenCat"></p>
<h1 align="center">TokenCat</h1>
<p align="center">A cat in your taskbar that watches your AI plan limits<br><a href="../README.md">한국어</a> · <b>English</b></p>

## Install

Open **PowerShell** from the Start menu, paste this, and press Enter.

```powershell
irm https://raw.githubusercontent.com/grkygrt1476/token-cat/main/install.ps1 | iex
```

That is all. The cat shows up in your taskbar. Works on Windows 10 and 11.

![Preview](preview.en.png)

## How to use it

- **Click a ring** for the details. The first time, press [Connect] there.
- **Right-click** to choose which AIs to show, the place, the look and the language.
- **Drag it off** the taskbar and it becomes a small window. Pull its sides to make it wider.
- **Click the cat** to swap it for a pixel drawing you get from GPT or Claude.
- A small **NEW** shows when a version is out. To remove it, use [Installed apps] in Windows Settings.

| Read by itself | Pasted in |
|---|---|
| Claude, Codex (GPT), Gemini, GitHub Copilot, Grok | Perplexity, legacy Cursor plans, one of your choice |

<details>
<summary>How it reads them</summary>

It asks each company's own program. If that is missing, [Connect] offers to install it.

- Gemini shows the limits of Antigravity CLI (1.5.22 or later).
- Grok is read through an undocumented call that may break when Grok is updated. New Cursor (Grok Build) plans share this limit.
- I found no official way to read Perplexity and legacy Cursor plans. Copy the whole usage page and paste it in, or click the bar.
</details>

<details>
<summary>Privacy and safety</summary>

- It never reads or keeps passwords, cookies or sign-in tokens. You sign in only with each company's own program and your browser.
- It sends your usage nowhere. The only address it opens itself is GitHub, to look for new versions, and you can turn that off in the menu.
- The install line only installs a file that matches the SHA-256 on GitHub. Everything it does is in [install.ps1](../install.ps1).
- Settings are in `%APPDATA%\TokenCat`.
- If an administrator has blocked it on a work computer, please ask them.
</details>

<details>
<summary>Download by hand, build, fork</summary>

- Get `TokenCat.exe` from [Releases](https://github.com/grkygrt1476/token-cat/releases/latest) and double-click it. It is a personal program without a signature, so Windows may show "Windows protected your PC". If the file came from here, choose [More info] - [Run anyway].
- Build: `go -C src build -ldflags "-H windowsgui -s -w" -o TokenCat.exe .` (all you need is Go)
- Push a tag such as `v1.8` to your fork and GitHub builds a release. Copies built that way follow your fork.
- The default pet is `src/pets/cat.txt`, the English words are in `src/words.go`, and the services are in `src/model.go`.
</details>

---

[MIT license](../LICENSE) · Free for anyone to use, change and share. A personal project, not affiliated with OpenAI, Anthropic, Google, GitHub, xAI or Perplexity. Their names are their trademarks.
