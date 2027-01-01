---
layout: app

permalink: /Cerium/
description: "Runs Claude Code, Codex, Cursor, OpenCode, Muse Code, Antigravity, GitHub Copilot, Grok Build, and Devin together in one thread."
license: "Apache-2.0"

icons:
  - Cerium/icons/512x512/cerium.png

screenshots:
  - Cerium/screenshot.png

authors:
  - name: "CeriumHQ"
    url: "https://github.com/CeriumHQ"

links:
  - type: GitHub
    url: CeriumHQ/cerium
  - type: Download
    url: https://github.com/CeriumHQ/cerium/releases

desktop:
  Desktop Entry:
    Name: Cerium
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: cerium
    StartupWMClass: cerium
    X-AppImage-Version: 0.25.0
    Comment: Runs Claude Code, Codex, Cursor, OpenCode, Muse Code, Antigravity, GitHub
      Copilot, Grok Build, and Devin together in one thread.
    MimeType: x-scheme-handler/cerium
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
    X-AppImage-Glibc-Required: GLIBC_2.28
    X-AppImage-Payload-License: Apache-2.0
---
