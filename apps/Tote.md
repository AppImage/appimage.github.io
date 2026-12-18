---
layout: app

permalink: /Tote/
description: "One window for all your LLMs - web apps, native apps and CLI agents organized around workspaces."
license: "MIT"

icons:
  - Tote/icons/512x512/tote.png

screenshots:
  - Tote/screenshot.png

authors:
  - name: "yusufkaraaslan"
    url: "https://github.com/yusufkaraaslan"

links:
  - type: GitHub
    url: yusufkaraaslan/tote
  - type: Download
    url: https://github.com/yusufkaraaslan/tote/releases

desktop:
  Desktop Entry:
    Name: Tote
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: tote
    StartupWMClass: tote
    X-AppImage-Version: 0.5.18
    Comment: One window for all your LLMs - web apps, native apps and CLI agents organized
      around workspaces.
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: MIT

electron: {"name":"tote","productName":"Tote","version":"0.5.18","description":"One window for all your LLMs - web apps, native apps and CLI agents organized around workspaces.","main":"src/main/main.js","license":"MIT","author":{"name":"yusyus","email":"yusufkaraaslan.yk@gmail.com"},"dependencies":{"@xterm/addon-fit":"^0.11.0","@xterm/addon-serialize":"^0.14.0","@xterm/headless":"^6.0.0","@xterm/xterm":"^6.0.0","chokidar":"^6.0.0","node-pty":"^1.0.0","ws":"^8.23.1"},"allowScripts":{"node-pty@1.1.0":true},"engines":{"node":">=22.22.0"},"desktopName":"tote.desktop","overrides":{"minimatch@>=7 <11":"11.0.9"}}
---
