---
layout: app

permalink: /Forkline/
description: "Decision lineage for multi-agent development. Every fork, every road not taken — live, replayable, shared by Claude Code, Codex, Antigravity and any MCP agent."
license: "MIT"

icons:
  - Forkline/icons/1024x1024/forkline.png

screenshots:
  - Forkline/screenshot.png

authors:
  - name: "Init-Blank-Studio"
    url: "https://github.com/Init-Blank-Studio"

links:
  - type: GitHub
    url: Init-Blank-Studio/forkline
  - type: Download
    url: https://github.com/Init-Blank-Studio/forkline/releases

desktop:
  Desktop Entry:
    Name: Forkline
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: forkline
    StartupWMClass: Forkline
    X-AppImage-Version: 1.1.1
    Comment: Decision lineage for multi-agent development. Every fork, every road not
      taken — live, replayable, shared by Claude Code, Codex, Antigravity and any MCP
      agent.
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

electron: {"name":"forkline","version":"1.1.1","description":"Decision lineage for multi-agent development. Every fork, every road not taken — live, replayable, shared by Claude Code, Codex, Antigravity and any MCP agent.","license":"MIT","author":"Init Blank Studio","homepage":"https://github.com/Init-Blank-Studio/forkline#readme","repository":{"type":"git","url":"git+https://github.com/Init-Blank-Studio/forkline.git"},"bugs":{"url":"https://github.com/Init-Blank-Studio/forkline/issues"},"main":"app/main.js","bin":{"forkline":"bin/forkline.js"},"files":["bin/","lib/","app/","build/icon.png","README.md","README.*.md","LICENSE","AGENT_SETUP.md","docs/PROTOCOL.md"],"engines":{"node":">=18"},"dependencies":{"electron-updater":"^6.8.11"}}
---
