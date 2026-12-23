---
layout: app

permalink: /DiffStation/
description: "Open-source desktop Git client: simple for everyday work, powerful like a full Git GUI (commit graph, line staging, merge editor)."
license: "GPL-3.0"

icons:
  - DiffStation/icons/1024x1024/diffstation.png

screenshots:
  - DiffStation/screenshot.png

authors:
  - name: "its-ahsanhabib"
    url: "https://github.com/its-ahsanhabib"

links:
  - type: GitHub
    url: its-ahsanhabib/DiffStation
  - type: Download
    url: https://github.com/its-ahsanhabib/DiffStation/releases

desktop:
  Desktop Entry:
    Name: DiffStation
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: diffstation
    StartupWMClass: diffstation
    X-AppImage-Version: 0.2.0
    Comment: 'Open-source desktop Git client: simple for everyday work, powerful like
      a full Git GUI (commit graph, line staging, merge editor).'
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
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"diffstation","productName":"DiffStation","desktopName":"diffstation.desktop","version":"0.2.0","description":"Open-source desktop Git client: simple for everyday work, powerful like a full Git GUI (commit graph, line staging, merge editor).","main":"./out/main/index.js","license":"GPL-3.0-or-later","private":true,"dependencies":{"@lydell/node-pty":"1.2.0-beta.19","@maxgraph/core":"0.25.3","@parcel/watcher":"^2.6.0","@xterm/addon-fit":"^0.11.0","@xterm/addon-web-links":"^0.12.0","@xterm/xterm":"^6.0.0","dugite":"^2.7.1","electron-updater":"^6.8.11"}}
---
