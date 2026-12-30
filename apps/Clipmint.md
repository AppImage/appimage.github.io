---
layout: app

permalink: /Clipmint/
description: "Free AI video clipper: long video in, captioned vertical clips out."
license: "MIT"

icons:
  - Clipmint/icons/512x512/clipmint.png

screenshots:
  - Clipmint/screenshot.png

authors:
  - name: "bennettc1213"
    url: "https://github.com/bennettc1213"

links:
  - type: GitHub
    url: bennettc1213/clipmint-app
  - type: Download
    url: https://github.com/bennettc1213/clipmint-app/releases

desktop:
  Desktop Entry:
    Name: Clipmint
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: clipmint
    StartupWMClass: Clipmint
    X-AppImage-Version: 1.9.1
    Comment: 'Free AI video clipper: long video in, captioned vertical clips out.'
    Categories: AudioVideo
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
    X-AppImage-Payload-License: MIT

electron: {"name":"clipmint","productName":"Clipmint","version":"1.9.1","description":"Free AI video clipper: long video in, captioned vertical clips out.","author":"Bennett Church (BencStudio)","license":"MIT","main":"main.js","repository":{"type":"git","url":"https://github.com/bennettc1213/clipmint-app.git"}}
---
