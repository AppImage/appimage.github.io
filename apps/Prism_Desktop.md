---
layout: app

permalink: /Prism_Desktop/
description: "Home Assistant Tray Application"
license: "MIT"

icons:
  - Prism_Desktop/icons/256x256/prism-desktop.png

screenshots:
  - Prism_Desktop/screenshot.png

authors:
  - name: "lasselian"
    url: "https://github.com/lasselian"

links:
  - type: GitHub
    url: lasselian/prism-desktop
  - type: Download
    url: https://github.com/lasselian/prism-desktop/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: PrismDesktop
    Comment: Home Assistant Tray Application
    Exec: PrismDesktop
    Icon: prism-desktop
    Categories: Utility
    Terminal: false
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
