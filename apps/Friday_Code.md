---
layout: app

permalink: /Friday_Code/
description: "One app for all your coding agents: Claude Code, Codex, Cursor and more, side by side or splitting a job, on your own computer. No account, nothing hosted."
license: "MIT"

icons:
  - Friday_Code/icons/1024x1024/friday-work.png

screenshots:
  - Friday_Code/screenshot.png

authors:
  - name: "splashxmoon"
    url: "https://github.com/splashxmoon"

links:
  - type: GitHub
    url: splashxmoon/friday-code
  - type: Download
    url: https://github.com/splashxmoon/friday-code/releases

desktop:
  Desktop Entry:
    Name: Friday
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: friday-work
    StartupWMClass: Friday
    X-AppImage-Version: 0.4.5
    Comment: 'One app for all your coding agents: Claude Code, Codex, Cursor and more,
      side by side or splitting a job, on your own computer. No account, nothing hosted.'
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
---
