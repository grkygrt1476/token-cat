<p align="center"><img src="icon.png" width="96" alt="TokenCat"></p>
<h1 align="center">TokenCat</h1>
<p align="center">AI plan usage dashboard, with a cat</p>
<p align="center"><a href="../README.md">한국어</a> · <b>English</b></p>
<p align="center">
<a href="https://github.com/grkygrt1476/token-cat/releases/latest"><img src="https://img.shields.io/github/v/release/grkygrt1476/token-cat?label=release" alt="Release"></a>
<img src="https://img.shields.io/badge/Windows-10%20%7C%2011-0078D4" alt="Windows 10 | 11">
<img src="https://img.shields.io/badge/macOS-13%2B-555555" alt="macOS 13+">
<a href="../LICENSE"><img src="https://img.shields.io/badge/license-PolyForm%20Shield-blue" alt="PolyForm Shield License 1.0.0"></a>
</p>

![TokenCat preview](preview.en.png)

## Features

- **AI usage monitoring**: shows limits and reset times for Claude, Codex (GPT), Gemini, GitHub Copilot and Grok automatically.
- **Trend alerts**: the cat tells you in a speech bubble at 80% and 95%, or when a limit is likely to run out before it resets.
- **News alerts**: the cat tips you off when limits are reset or plans change. Official announcements are marked "News", anything unconfirmed "Rumor", and a click opens the source.
- **Account and plan**: shown under each ring, and covered with one click.
- **System monitoring**: CPU, RAM and GPU usage alongside. NVIDIA, AMD, Intel and Apple silicon graphics are supported.
- **Taskbar, menu bar or window**: it lives in the taskbar on Windows and in the menu bar on the Mac, and detaches as a window.
- **Custom characters**: replace the default cat with pixel art made by your AI. It speaks up now and then; add your own lines or turn it off.
- **Multiple monitors, light and dark mode, Korean and English**.

## Installation

### Windows 10 / 11

**[Download TokenCat.exe](https://github.com/grkygrt1476/token-cat/releases/latest/download/TokenCat.exe)** and double-click it to install.

If Windows shows "Windows protected your PC", choose **More info > Run anyway**. It appears because the app is not code-signed yet.

<details>
<summary>Install with a command, without that warning</summary>

Press `Windows key + R`, paste this and press Enter. It works in PowerShell too.

```powershell
powershell -c "irm https://raw.githubusercontent.com/grkygrt1476/token-cat/main/install.ps1 | iex"
```
</details>

To uninstall: Windows Settings > **Installed apps**

### macOS 13 or later (beta)

Run this in the Terminal. Apple silicon and Intel are both supported.

```bash
curl -fsSL https://raw.githubusercontent.com/grkygrt1476/token-cat/main/install.sh | bash
```

To uninstall: move TokenCat from the Applications folder to the Trash

## Usage

| Action | Result |
|---|---|
| Click a ring | View details, connect an account |
| **+** button | Add or remove services |
| Right-click | Settings (visible items, layout, view, language and more) |
| Drag | Move it, or detach it as a window (Mac: the detach button in the dashboard) |
| Hover over CPU·RAM and click **×** | Hide system usage (Mac: right-click menu) |
| Click **×** beside an account | Cover the account (click the bar to show it again) |
| Click stacked bubbles | Spread them out |
| Hover over an hour square | See that hour's usage (window mode) |
| Click the character | Change the character, add lines |

When a new version is out, your character tells you in a speech bubble. Update or restore an earlier version from the version history.

## Supported services

| Service | Connection |
|---|---|
| Claude | Automatic (Claude Code) or manual entry |
| Codex (GPT) | Automatic (Codex CLI) or manual entry |
| Gemini | Automatic (Antigravity CLI 1.5.22 or later) |
| GitHub Copilot | Automatic (GitHub Copilot CLI) |
| GitHub Actions usage | Automatic (GitHub CLI) |
| Grok, new Cursor plans | Automatic (Grok Build) |
| Perplexity, legacy Cursor plans, other services | Manual entry |

Automatic connections need each service's official program. If it isn't installed, press **Connect** to install it. If you have the Claude or ChatGPT (Codex) desktop app, the program inside it is used; you may need to sign in once.

Claude and Codex also work without installing anything. Press **No install** in the dashboard, copy the whole usage page, then press the paste button. These numbers do not refresh by themselves.

GitHub Actions compares what your private repositories used with the monthly amount in your personal plan (Free, Pro). Public repositories are free and not counted. Reading usage needs the `user` permission for GitHub CLI; press **Connect** to approve it in your browser.

> Grok uses an undocumented call and may stop working after a Grok update.

## Privacy

- Passwords, cookies and sign-in tokens are never read or stored. You sign in through each service's official program and your browser.
- Account names and plans come from each official program, are only shown on screen, and are never stored.
- Usage data is never sent anywhere. The only address the app contacts itself is GitHub, to check for updates and news ([news.json](news.json)), and you can turn each off in the right-click menu.
- The install script only installs a file that matches the SHA-256 listed on GitHub. ([install.ps1](../install.ps1), [install.sh](../install.sh))
- Settings are stored in `%APPDATA%\TokenCat` (Windows) or `~/Library/Application Support/TokenCat` (Mac).

<details>
<summary><b>Manual installation</b></summary>

**Windows**: earlier versions are under [Releases](https://github.com/grkygrt1476/token-cat/releases). If a work PC blocks it, contact your administrator.

**Mac**: the app is not notarized by Apple, so macOS may block a copy downloaded with a browser. Installing with the Terminal command above is recommended.
</details>

<details>
<summary><b>Build and development</b></summary>

All you need is Go. There are no external libraries.

```
go -C src test .
go -C src build -ldflags "-H windowsgui -s -w" -o TokenCat.exe .   # Windows
./tools/mac/build.sh                                               # Mac (needs Xcode command line tools)
```

- Services: `src/model.go` / English text: `src/words.go` / default character: `src/pets/cat.txt` / lines: `src/pets/lines.en.txt`
- Push a tag such as `v1.9` to a fork to create a release automatically. Builds made that way follow the fork's updates. See [License](#license) for what may be distributed.
</details>

## License

[PolyForm Shield 1.0.0](../LICENSE)

Free to use and modify, for individuals and companies alike. It may not be used to provide a product that competes with TokenCat, even a free one. The license text is what counts. Version 1.7 and code published before the license change stay under the MIT License.

Required Notice: Copyright 2026 grkygrt1476 (https://github.com/grkygrt1476/token-cat)

A personal project, not affiliated with OpenAI, Anthropic, Google, GitHub, xAI, Perplexity or Cursor. Service names are trademarks of their owners.

## Contact

Bug reports, feature requests and anything else: [grkygrt1476@gmail.com](mailto:grkygrt1476@gmail.com)
