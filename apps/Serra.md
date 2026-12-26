---
layout: app

permalink: /Serra/
description: "A bridge from your team chat to the coding agents on your Mac: chat requests become T3 Code worktree threads. Slack today, more channels planned."
license: "MIT"

icons:
  - Serra/icons/1024x1024/serra.png

screenshots:
  - Serra/screenshot.png

authors:
  - name: "isacssw"
    url: "https://github.com/isacssw"

links:
  - type: GitHub
    url: isacssw/serra
  - type: Download
    url: https://github.com/isacssw/serra/releases

desktop:
  Desktop Entry:
    Name: Serra
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: serra
    StartupWMClass: dev.serra.app
    X-AppImage-Version: 0.1.0-alpha.13
    Comment: 'A bridge from your team chat to the coding agents on your Mac: chat requests
      become T3 Code worktree threads. Slack today, more channels planned.'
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT
---
