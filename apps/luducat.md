---
layout: app

permalink: /luducat/
description: "Cross-platform game catalogue browser"

icons:
  - luducat/icons/256x256/luducat.png

screenshots:
  - luducat/screenshot.png

authors:
  - name: "luducat"
    url: "https://github.com/luducat"

links:
  - type: GitHub
    url: luducat/luducat
  - type: Download
    url: https://github.com/luducat/luducat/releases

desktop:
  Desktop Entry:
    Name: luducat
    Comment: Cross-platform game catalogue browser
    Exec: luducat-entry
    Icon: luducat
    Type: Application
    Categories: Game
    StartupWMClass: luducat
    X-AppImage-Version: 0.8.7
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
---
