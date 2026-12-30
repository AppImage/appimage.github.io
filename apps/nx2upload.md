---
layout: app

permalink: /nx2upload/
description: "Desktop app and console companion for a Switch 2 with kaiHEN: files, homebrew, mods, cheats, saves and captures."
license: "GPL-3.0"

icons:
  - nx2upload/icons/1024x1024/nx2upload.png

screenshots:
  - nx2upload/screenshot.png

authors:
  - name: "nx2upload"
    url: "https://github.com/nx2upload"

links:
  - type: GitHub
    url: nx2upload/nx2upload
  - type: Download
    url: https://github.com/nx2upload/nx2upload/releases

desktop:
  Desktop Entry:
    Name: nx2upload
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: nx2upload
    StartupWMClass: nx2upload
    X-AppImage-Version: 0.1.3
    Comment: 'Desktop app and console companion for a Switch 2 with kaiHEN: files, homebrew,
      mods, cheats, saves and captures.'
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"nx2upload","version":"0.1.3","private":true,"description":"Desktop app and console companion for a Switch 2 with kaiHEN: files, homebrew, mods, cheats, saves and captures.","author":{"name":"nx2upload","email":"nx2upload@users.noreply.github.com"},"homepage":"https://github.com/nx2upload/nx2upload","repository":{"type":"git","url":"git+https://github.com/nx2upload/nx2upload.git"},"license":"GPL-3.0-or-later","type":"module","engines":{"node":">=20"},"dependencies":{"basic-ftp":"^6.2.8","react":"^19.3.1","react-dom":"^19.3.1","ssh2":"^2.0.0","yauzl":"^3.4.0"},"main":"dist/desktop/main.js"}
---
