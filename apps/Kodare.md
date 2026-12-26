---
layout: app

permalink: /Kodare/
description: "Terminal-centric engineering workspace"

icons:
  - Kodare/icons/128x128/kodare.png

screenshots:
  - Kodare/screenshot.png

authors:
  - name: "skoglind"
    url: "https://github.com/skoglind"

links:
  - type: GitHub
    url: skoglind/kodare
  - type: Download
    url: https://github.com/skoglind/kodare/releases

desktop:
  Desktop Entry:
    Categories: Development
    Comment: Terminal-centric engineering workspace
    Exec: kodare
    StartupWMClass: kodare
    Icon: kodare
    Name: Kodare
    Terminal: false
    Type: Application
    Actions: decisions
  Desktop Action decisions:
    Name: Decision Inbox
    Exec: kodare --decisions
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
---
