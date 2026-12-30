<p align="center"><img src="icon.png" width="96" alt="TokenCat"></p>
<h1 align="center">TokenCat</h1>
<p align="center">See your AI plan usage at a glance, right in the Windows taskbar</p>
<p align="center"><a href="../README.md">한국어</a> · <b>English</b></p>
<p align="center">
<a href="https://github.com/grkygrt1476/token-cat/releases/latest"><img src="https://img.shields.io/github/v/release/grkygrt1476/token-cat?label=release" alt="Release"></a>
<img src="https://img.shields.io/badge/Windows-10%20%7C%2011-0078D4" alt="Windows 10 | 11">
<a href="../LICENSE"><img src="https://img.shields.io/badge/license-MIT-green" alt="MIT License"></a>
</p>

![TokenCat preview](preview.en.png)

## Features

- **AI usage monitoring**: shows limits and reset times for Claude, Codex (GPT), Gemini, GitHub Copilot and Grok automatically.
- **Limit alerts**: notifies you at 80% and 95%, or when a limit is likely to run out before it resets.
- **System monitoring**: CPU, RAM and GPU (NVIDIA) usage alongside.
- **Taskbar or window**: pin it to the taskbar or detach it as a window.
- **Custom characters**: replace the default cat with pixel art made by your AI. It speaks up now and then; add your own lines or turn it off.
- **Multiple monitors, light and dark mode, Korean and English**.

## Installation

Run this in PowerShell. Windows 10 and 11 are supported.

```powershell
irm https://raw.githubusercontent.com/grkygrt1476/token-cat/main/install.ps1 | iex
```

To uninstall, use **Installed apps** in Windows Settings.

## Usage

| Action | Result |
|---|---|
| Click a ring | View details, connect an account |
| **+** button | Add or remove services |
| Right-click | Settings (visible items, layout, view, language and more) |
| Drag | Move it, or detach it as a window |
| Hover over CPU·RAM and click **×** | Hide system usage |
| Hover over an hour square | See that hour's usage (window mode) |
| Click the character | Change the character, add lines |

When a new version is out, your character tells you in a speech bubble. Update or restore an earlier version from the version history.

## Supported services

| Service | Connection |
|---|---|
| Claude | Automatic (Claude Code) |
| Codex (GPT) | Automatic (Codex CLI) |
| Gemini | Automatic (Antigravity CLI 1.5.22 or later) |
| GitHub Copilot | Automatic (GitHub Copilot CLI) |
| Grok, new Cursor plans | Automatic (Grok Build) |
| Perplexity, legacy Cursor plans, other services | Manual entry |

Automatic connections need each service's official program. If it isn't installed, press **Connect** to install it.

> Grok uses an undocumented call and may stop working after a Grok update.

## Privacy

- Passwords, cookies and sign-in tokens are never read or stored. You sign in through each service's official program and your browser.
- Usage data is never sent anywhere. The only address the app contacts itself is GitHub, to check for updates, and you can turn that off in the settings.
- The install script only installs a file that matches the SHA-256 listed on GitHub. ([install.ps1](../install.ps1))
- Settings are stored in `%APPDATA%\TokenCat`.

<details>
<summary><b>Manual installation</b></summary>

Download `TokenCat.exe` from [Releases](https://github.com/grkygrt1476/token-cat/releases/latest) and run it. The app is not code-signed, so Windows may show "Windows protected your PC". If the file came from this repository, choose **More info > Run anyway**. If a work PC blocks it, contact your administrator.
</details>

<details>
<summary><b>Build and development</b></summary>

All you need is Go. There are no external libraries.

```
go -C src test .
go -C src build -ldflags "-H windowsgui -s -w" -o TokenCat.exe .
```

- Services: `src/model.go` / English text: `src/words.go` / default character: `src/pets/cat.txt` / lines: `src/pets/lines.en.txt`
- Push a tag such as `v1.9` to a fork to create a release automatically. Builds made that way follow the fork's updates.
</details>

## License

[MIT](../LICENSE)

A personal project, not affiliated with OpenAI, Anthropic, Google, GitHub, xAI, Perplexity or Cursor. Service names are trademarks of their owners.
