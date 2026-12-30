---
layout: app

permalink: /PersonalClaw/
description: "PersonalClaw — AI agent desktop app"
license: "MIT"

icons:
  - PersonalClaw/icons/1024x1024/personalclaw-desktop.png

screenshots:
  - PersonalClaw/screenshot.png

authors:
  - name: "PersonalClaw"
    url: "https://github.com/PersonalClaw"

links:
  - type: GitHub
    url: PersonalClaw/PersonalClaw
  - type: Download
    url: https://github.com/PersonalClaw/PersonalClaw/releases

desktop:
  Desktop Entry:
    Name: PersonalClaw
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: personalclaw-desktop
    StartupWMClass: personalclaw-desktop
    X-AppImage-Version: 0.4.7
    Comment: PersonalClaw — AI agent desktop app
    MimeType: x-scheme-handler/personalclaw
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
    X-AppImage-Glibc-Required: GLIBC_2.38
    X-AppImage-Payload-License: MIT

electron: {"name":"personalclaw-desktop","version":"0.4.7","description":"PersonalClaw — AI agent desktop app","homepage":"https://personalclaw.dev","license":"MIT","desktopName":"personalclaw-desktop","main":"main.js"}
---
