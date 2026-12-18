---
layout: app

permalink: /ShellLeap/
description: "Advanced SSH & SFTP Client"
license: "GPL-3.0"

icons:
  - ShellLeap/icons/128x128/shell-leap.png

screenshots:
  - ShellLeap/screenshot.png

authors:
  - name: "shareefsakk2"
    url: "https://github.com/shareefsakk2"

links:
  - type: GitHub
    url: shareefsakk2/shellleap
  - type: Download
    url: https://github.com/shareefsakk2/shellleap/releases

desktop:
  Desktop Entry:
    Name: ShellLeap
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: shell-leap
    StartupWMClass: ShellLeap
    X-AppImage-Version: 1.2.5
    Comment: Advanced SSH & SFTP Client
    Categories: Utility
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
    X-AppImage-Glibc-Required: GLIBC_2.42
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"shell-leap","version":"1.2.5","description":"Advanced SSH & SFTP Client","author":"Shareef","main":"dist/electron/main.js","dependencies":{"@anthropic-ai/sdk":"^1.20.0","node-pty":"^1.1.0","ssh2":"^1.17.0","ssh2-sftp-client":"^12.0.1"},"license":"GPL-3.0-or-later"}
---
