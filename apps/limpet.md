---
layout: app

permalink: /limpet/
description: "limpet - a tabbed terminal with resilient SSH, inline images, drag-and-drop upload and any number of coding-agent accounts (Windows, macOS, Linux)"

icons:
  - limpet/icons/1024x1024/limpet.png

screenshots:
  - limpet/screenshot.png

authors:
  - name: "samuelwbarber"
    url: "https://github.com/samuelwbarber"

links:
  - type: GitHub
    url: samuelwbarber/limpet
  - type: Download
    url: https://github.com/samuelwbarber/limpet/releases

desktop:
  Desktop Entry:
    Name: limpet
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: limpet
    StartupWMClass: limpet
    X-AppImage-Version: 0.1.6
    Comment: limpet - a tabbed terminal with resilient SSH, inline images, drag-and-drop
      upload and any number of coding-agent accounts (Windows, macOS, Linux)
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

electron: {"name":"limpet","productName":"limpet","version":"0.1.6","description":"limpet - a tabbed terminal with resilient SSH, inline images, drag-and-drop upload and any number of coding-agent accounts (Windows, macOS, Linux)","author":"samuelwbarber","main":"src/main.js","license":"MIT","dependencies":{"@xterm/addon-fit":"^0.10.0","@xterm/addon-image":"^0.9.0","@xterm/addon-search":"^0.15.0","@xterm/addon-web-links":"^0.11.0","@xterm/xterm":"^5.5.0","electron-updater":"^6.8.9","node-pty":"^1.1.0","ssh2":"^1.17.0"}}
---
