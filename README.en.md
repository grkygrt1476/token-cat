<p align="center"><img src="docs/icon.png" width="112" alt="TokenCat"></p>
<h1 align="center">TokenCat</h1>
<p align="center">A cat in your taskbar that watches your AI plan limits<br><a href="README.md">한국어</a> · <b>English</b></p>

![Preview](docs/preview.en.png)

TokenCat shows how much of your Claude, Codex (GPT), Gemini, Copilot and Grok limits is used, next to CPU, GPU and RAM, right in the Windows 10/11 taskbar. It is one file, and speaks English and Korean.

## Install

Open PowerShell from the Start menu and paste this line. You do not need administrator rights.

```powershell
irm https://raw.githubusercontent.com/grkygrt1476/token-cat/main/install.ps1 | iex
```

It gets the latest version, checks it against GitHub's SHA-256, puts it in your own programs folder and starts it. Run it again to update. Everything it does is in [install.ps1](install.ps1).

To do it by hand, get `TokenCat.exe` from [Releases](../../releases/latest) and double-click it. It is a personal program without a signature, so Windows may show "Windows protected your PC". If the file came from this page, choose [More info] - [Run anyway].

When a new version is out, a small NEW shows. Click it to read what changed, update, or go back to an earlier version.

To remove it, open [Apps] - [Installed apps] in Windows Settings and uninstall TokenCat. Your settings stay in `%APPDATA%\TokenCat`.

If an administrator has blocked it on a work computer, please ask them.

## What it shows

It starts with GPT and Claude. Turn on the others with a right-click - [Shown here].

| Service | How it is read |
|---|---|
| Codex (GPT) | By itself, from Codex CLI |
| Claude | By itself, from Claude Code |
| Gemini | By itself, from Antigravity CLI 1.5.22 or later |
| GitHub Copilot | By itself, from Copilot CLI |
| Grok | By itself, through an undocumented call that may break when Grok is updated. New Cursor (Grok Build) plans share this limit |
| Perplexity, legacy Cursor plans | I found no official way to read these. Copy the whole usage page and paste it in, or click the bar |
| Custom | Give it a name and an address, then the same way |

Off the taskbar it becomes a small window. Pull its sides to make it wider, and hide CPU, GPU and RAM with the screen button.

## Your own pixel pet

![The cat](docs/cat.gif)

1. Click the cat and choose [Copy the instructions for GPT or Claude]. The same text is in [pets/prompt.en.txt](pets/prompt.en.txt).
2. Paste it into GPT or Claude and say what you want.
3. Copy the answer and choose [Add the drawing I copied].

Drawings stay on your computer, in `%APPDATA%\TokenCat\pets`. See [pets/cat.txt](pets/cat.txt) for the format.

## Privacy

- It never reads or keeps passwords, cookies or sign-in tokens. You sign in only with each company's own program and your browser.
- It sends your usage nowhere. The only address it opens itself is GitHub, to look for and download new versions, and you can turn that off in the menu.
- Settings and the last three days of limits are in `%APPDATA%\TokenCat`. To remove everything, quit it and delete that folder and the exe.

## Build and fork

All you need is Go.

```powershell
go build -ldflags "-H windowsgui -s -w" -o TokenCat.exe .
```

- Push a tag such as `v1.8` to your fork and GitHub builds a release. Copies built that way follow your fork, not this repository.
- A download is used only when it matches the SHA-256 that GitHub gives. If a new version does not start, the one before comes back.
- The default pet is `pets/cat.txt`, the English words are in `words.go`, and the services are in `newServices` in `model.go`.

A personal project, not affiliated with OpenAI, Anthropic, Google, GitHub, xAI or Perplexity. Their names are their trademarks.

[MIT license](LICENSE): free for anyone to use, change and share. Just keep the license text with it.
