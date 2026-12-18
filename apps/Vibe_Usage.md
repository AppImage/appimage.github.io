---
layout: app

permalink: /Vibe_Usage/
description: "Track the quota left on Claude Code, Codex, Cursor, Antigravity and GitHub Copilot from the Windows tray, the macOS menu bar or the terminal"
license: "MIT"

icons:
  - Vibe_Usage/icons/128x128/vibe-usage.png

screenshots:
  - Vibe_Usage/screenshot.png

authors:
  - name: "mustafacagri"
    url: "https://github.com/mustafacagri"

links:
  - type: GitHub
    url: mustafacagri/vibe-usage
  - type: Download
    url: https://github.com/mustafacagri/vibe-usage/releases

desktop:
  Desktop Entry:
    Name: Vibe Usage
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: vibe-usage
    StartupWMClass: vibe-usage
    X-AppImage-Version: 0.2.25
    Comment: Track the quota left on Claude Code, Codex, Cursor, Antigravity and GitHub
      Copilot from the Windows tray, the macOS menu bar or the terminal
    Categories: Development
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT

electron: {"name":"vibe-usage","version":"0.2.25","description":"Track the quota left on Claude Code, Codex, Cursor, Antigravity and GitHub Copilot from the Windows tray, the macOS menu bar or the terminal","author":"Mustafa Çağrı Güven","license":"MIT","repository":{"type":"git","url":"git+https://github.com/mustafacagri/vibe-usage.git"},"homepage":"https://github.com/mustafacagri/vibe-usage#readme","bugs":{"url":"https://github.com/mustafacagri/vibe-usage/issues"},"type":"module","main":"build/main/main.js","bin":{"vibe-usage":"build/cli.js"},"files":["build/cli.js","build/core/","build/providers/","build/shared/","build/launchers/"],"engines":{"node":">=24"},"dependencies":{"electron-updater":"6.8.10"},"desktopName":"vibe-usage.desktop"}
---
