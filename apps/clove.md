---
layout: app

permalink: /clove/
description: "clove desktop app"
license: "MIT"

icons:
  - clove/icons/128x128/clove-desktop.png

screenshots:
  - clove/screenshot.png

authors:
  - name: "pierre-borckmans"
    url: "https://github.com/pierre-borckmans"

links:
  - type: GitHub
    url: pierre-borckmans/clove
  - type: Download
    url: https://github.com/pierre-borckmans/clove/releases

desktop:
  Desktop Entry:
    Categories: Development
    Comment: clove desktop app
    Exec: clove-desktop
    StartupWMClass: clove-desktop
    Icon: clove-desktop
    Name: clove
    Terminal: false
    Type: Application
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
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: MIT
---
