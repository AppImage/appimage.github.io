---
layout: app

permalink: /Pilothouse/
description: "Pilothouse: a desktop cockpit for macOS, Windows and Linux with tabbed embedded terminals for Claude Code, Codex and other terminal AI agents"
license: "MIT"

icons:
  - Pilothouse/icons/1024x1024/pilothouse.png

screenshots:
  - Pilothouse/screenshot.png

authors:
  - name: "aemresrbyk"
    url: "https://github.com/aemresrbyk"

links:
  - type: GitHub
    url: aemresrbyk/pilothouse
  - type: Download
    url: https://github.com/aemresrbyk/pilothouse/releases

desktop:
  Desktop Entry:
    Name: Pilothouse
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: pilothouse
    StartupWMClass: Pilothouse
    X-AppImage-Version: 1.14.0
    Comment: 'Pilothouse: a desktop cockpit for macOS, Windows and Linux with tabbed
      embedded terminals for Claude Code, Codex and other terminal AI agents'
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: MIT

electron: {"name":"pilothouse","version":"1.14.0","description":"Pilothouse: a desktop cockpit for macOS, Windows and Linux with tabbed embedded terminals for Claude Code, Codex and other terminal AI agents","main":"dist-electron/main.js","author":"Ali Emre Sarıbıyık (aemresrbyk) <https://github.com/aemresrbyk>","repository":{"type":"git","url":"https://github.com/aemresrbyk/pilothouse.git"},"bugs":{"url":"https://github.com/aemresrbyk/pilothouse/issues"},"homepage":"https://usepilothouse.com","license":"MIT","dependencies":{"electron-updater":"^6.8.11","node-pty":"^1.1.0"}}
---
