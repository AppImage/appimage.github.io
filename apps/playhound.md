---
layout: app

permalink: /playhound/
description: "Audiovisual session engine and funscript video player with TCode/OSR device support"
license: "MIT"

icons:
  - playhound/icons/512x512/playhound.png

screenshots:
  - playhound/screenshot.png

authors:
  - name: "whatmekota"
    url: "https://github.com/whatmekota"

links:
  - type: GitHub
    url: whatmekota/playhound
  - type: Download
    url: https://github.com/whatmekota/playhound/releases

desktop:
  Desktop Entry:
    Name: playhound
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: playhound
    StartupWMClass: playhound
    X-AppImage-Version: 2.4.8
    Comment: Audiovisual session engine and funscript video player with TCode/OSR device
      support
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

electron: {"name":"playhound","productName":"playhound","version":"2.4.8","description":"Audiovisual session engine and funscript video player with TCode/OSR device support","author":"playhound","private":true,"type":"module","main":"desktop/main.mjs"}
---
