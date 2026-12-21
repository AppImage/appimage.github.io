---
layout: app

permalink: /VibeBar/
description: "Lightweight cross-platform tray monitor for Antigravity, Codex, Claude Code, and Grok quotas and offline local token usage"
license: "MIT"

icons:
  - VibeBar/icons/128x128/vibebar.png

screenshots:
  - VibeBar/screenshot.png

authors:
  - name: "NanmiCoder"
    url: "https://github.com/NanmiCoder"

links:
  - type: GitHub
    url: NanmiCoder/VibeBar
  - type: Download
    url: https://github.com/NanmiCoder/VibeBar/releases

desktop:
  Desktop Entry:
    Categories: Utility
    Comment: Lightweight cross-platform tray monitor for Antigravity, Codex, Claude
      Code, and Grok quotas and offline local token usage
    Exec: vibebar
    StartupWMClass: vibebar
    Icon: vibebar
    Name: VibeBar
    Terminal: false
    Type: Application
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
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: MIT
---
