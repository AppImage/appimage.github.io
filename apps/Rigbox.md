---
layout: app

permalink: /Rigbox/
description: "Manage the skills and plugins of Claude Code and Codex."
license: "MIT"

icons:
  - Rigbox/icons/128x128/rigbox.png

screenshots:
  - Rigbox/screenshot.png

authors:
  - name: "necessarius03"
    url: "https://github.com/necessarius03"

links:
  - type: GitHub
    url: necessarius03/rigbox
  - type: Download
    url: https://github.com/necessarius03/rigbox/releases

desktop:
  Desktop Entry:
    Name: Rigbox
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: rigbox
    StartupWMClass: Rigbox
    X-AppImage-Version: 0.1.12
    Comment: Manage the skills and plugins of Claude Code and Codex.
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

electron: {"name":"@rigbox/desktop","productName":"Rigbox","version":"0.1.12","license":"MIT","private":true,"type":"module","main":"out/main/index.js","description":"Manage the skills and plugins of Claude Code and Codex.","author":"Hieu Nguyen Trung","homepage":"https://github.com/necessarius03/rigbox","dependencies":{"jsonc-parser":"^3.3.1"}}
---
