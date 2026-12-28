---
layout: app

permalink: /OpenGTM/
description: "Local and connected OpenGTM workspaces"
license: "AGPL-3.0"

icons:
  - OpenGTM/icons/512x512/opengtm-desktop.png

screenshots:
  - OpenGTM/screenshot.png

authors:
  - name: "debpalash"
    url: "https://github.com/debpalash"

links:
  - type: GitHub
    url: debpalash/OpenGTM
  - type: Download
    url: https://github.com/debpalash/OpenGTM/releases

desktop:
  Desktop Entry:
    Name: OpenGTM
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: opengtm-desktop
    StartupWMClass: opengtm-desktop
    X-AppImage-Version: 0.1.23
    Comment: Local and connected OpenGTM workspaces
    Categories: Office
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
    X-AppImage-Payload-License: AGPL-3.0

electron: {"name":"opengtm-desktop","version":"0.1.23","engineComponentVersion":"0.1.7","description":"Local and connected OpenGTM workspaces","author":"OpenGTM contributors","homepage":"https://github.com/debpalash/OpenGTM","desktopName":"opengtm-desktop.desktop","private":true,"type":"module","main":"desktop/main.mjs","dependencies":{"electron-updater":"6.8.11","ssh2":"1.17.0"}}
---
