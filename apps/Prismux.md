---
layout: app

permalink: /Prismux/
description: "你的纯本地 SuperAgent 24h Loop 编排工作台——原生驱动 Claude / Codex / AGY / DSH / OpenCode / Pi。"
license: "MIT"

icons:
  - Prismux/icons/128x128/prismux.png

screenshots:
  - Prismux/screenshot.png

authors:
  - name: "Fish-under-sea"
    url: "https://github.com/Fish-under-sea"

links:
  - type: GitHub
    url: Fish-under-sea/Prismux
  - type: Download
    url: https://github.com/Fish-under-sea/Prismux/releases

desktop:
  Desktop Entry:
    Name: Prismux
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: prismux
    StartupWMClass: io.prismux.desktop
    X-AppImage-Version: 1.0.0
    Comment: 你的纯本地 SuperAgent 24h Loop 编排工作台——原生驱动 Claude / Codex / AGY / DSH / OpenCode
      / Pi。
    MimeType: x-scheme-handler/prismux
    Categories: Development
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.39
    X-AppImage-Payload-License: MIT

electron: {"name":"prismux","version":"1.0.0","buildVersion":"1.0.0","prismuxCommitHash":"8342d2b3d62d","private":true,"packageManager":"pnpm@12.3.4","description":"你的纯本地 SuperAgent 24h Loop 编排工作台——原生驱动 Claude / Codex / AGY / DSH / OpenCode / Pi。","license":"MIT","homepage":"https://github.com/Fish-under-sea/Prismux","author":"Prismux","main":"apps/desktop/dist-electron/boot.cjs","dependencies":{"@ff-labs/fff-node":"0.11.0","ffi-rs":"1.3.2","node-pty":"^1.2.0-beta.15","playwright-core":"1.64.1","transcribe-cpp":"0.4.1","@crowecawcaw/xa11y":"0.15.4","electron-webauthn":"1.3.1","@ff-labs/fff-bin-linux-x64-gnu":"0.11.0","@ff-labs/fff-bin-linux-x64-musl":"0.11.0"}}
---
