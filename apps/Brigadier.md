---
layout: app

permalink: /Brigadier/
description: "Run all your AI coding agents side by side, in one app."
license: "MIT"

icons:
  - Brigadier/icons/512x512/brigadier.png

screenshots:
  - Brigadier/screenshot.png

authors:
  - name: "syncra-studio"
    url: "https://github.com/syncra-studio"

links:
  - type: GitHub
    url: syncra-studio/brigadier
  - type: Download
    url: https://github.com/syncra-studio/brigadier/releases

desktop:
  Desktop Entry:
    Name: Brigadier
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: brigadier
    StartupWMClass: sh.brigadier.app
    X-AppImage-Version: 1.1.0
    Comment: Run all your AI coding agents side by side, in one app.
    MimeType: inode/directory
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
    X-AppImage-Glibc-Required: GLIBC_2.39
    X-AppImage-Payload-License: MIT

electron: {"name":"brigadier","productName":"Brigadier","desktopName":"sh.brigadier.app.desktop","version":"1.1.0","license":"MIT","homepage":"https://brigadier.sh","private":true,"main":"app/main/dist/main.js","packageManager":"pnpm@12.18.0","dependencies":{"@base-ui/react":"1.9.0","@dnd-kit/dom":"0.5.3","@dnd-kit/react":"0.5.3","@lexical/clipboard":"0.53.0","@lexical/code-core":"0.53.0","@lexical/link":"0.53.0","@lexical/list":"0.53.0","@lexical/markdown":"0.53.0","@lexical/react":"0.53.0","@lexical/rich-text":"0.53.0","@lexical/selection":"0.53.0","@lexical/table":"0.53.0","@lexical/utils":"0.53.0","@pierre/diffs":"1.7.2","@xterm/addon-fit":"0.11.0","@xterm/xterm":"6.0.0","dompurify":"3.5.1","electron-updater":"6.8.12","highlight.js":"11.12.0","lexical":"0.53.0","marked":"18.4.0","pele":"1.13.0","react":"19.3.1","react-dom":"19.3.1","react-markdown":"10.1.0","remark-breaks":"4.0.0","remark-gfm":"4.0.1","shiki":"4.6.0","virtua":"0.56.0"}}
---
