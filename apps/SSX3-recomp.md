---
layout: app

permalink: /SSX3-recomp/
description: "Play SSX 3 from your own disc"
license: "GPL-2.0"

icons:
  - SSX3-recomp/icons/scalable/ssx3-recomp.svg

screenshots:
  - SSX3-recomp/screenshot.png

authors:
  - name: "koenhendriks"
    url: "https://github.com/koenhendriks"

links:
  - type: GitHub
    url: koenhendriks/SSX3-recomp
  - type: Download
    url: https://github.com/koenhendriks/SSX3-recomp/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: SSX 3 (recompiled)
    Comment: Play SSX 3 from your own disc
    Exec: AppRun
    Icon: ssx3-recomp
    Categories: Game
    Terminal: false
    StartupWMClass: ssx3-launcher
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
    X-AppImage-Glibc-Required: GLIBC_2.29
    X-AppImage-Payload-License: GPL-2.0
---
