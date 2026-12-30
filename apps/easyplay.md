---
layout: app

permalink: /easyplay/
description: "easyPLAY desktop shell (Electron) for Windows, macOS and Linux. Includes the server in-process plus site-browser mode with ad blocking and stream sniffing."
license: "MIT"

icons:
  - easyplay/icons/512x512/easyplay.png

screenshots:
  - easyplay/screenshot.png

authors:
  - name: "mjyoke1111"
    url: "https://github.com/mjyoke1111"

links:
  - type: GitHub
    url: mjyoke1111/EasyPlay
  - type: Download
    url: https://github.com/mjyoke1111/EasyPlay/releases

desktop:
  Desktop Entry:
    Name: easyPLAY
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: easyplay
    StartupWMClass: easyPLAY
    X-AppImage-Version: 3.9.10
    Comment: easyPLAY desktop shell (Electron) for Windows, macOS and Linux. Includes
      the server in-process plus site-browser mode with ad blocking and stream sniffing.
    MimeType: x-scheme-handler/easyplay
    Categories: AudioVideo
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: MIT

electron: {"name":"@easyplay/desktop","version":"3.9.10","private":true,"description":"easyPLAY desktop shell (Electron) for Windows, macOS and Linux. Includes the server in-process plus site-browser mode with ad blocking and stream sniffing.","license":"MIT","homepage":"https://github.com/mjyoke1111/EasyPlay","repository":{"type":"git","url":"https://github.com/mjyoke1111/EasyPlay.git","directory":"packages/desktop"},"bugs":{"url":"https://github.com/mjyoke1111/EasyPlay/issues"},"author":"easyPLAY contributors <easyplay@users.noreply.github.com>","engines":{"node":">=18"},"main":"main.cjs","dependencies":{"@easyplay/core":"*","@easyplay/server":"*","electron-updater":"^6.8.11"}}
---
