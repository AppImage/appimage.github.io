---
layout: app

permalink: /1-play/
description: "Watch YouTube without ads or an account"
license: "MIT"

icons:
  - 1-play/icons/128x128/bbm-tube.png

screenshots:
  - 1-play/screenshot.png

authors:
  - name: "xskysharma"
    url: "https://github.com/xskysharma"

links:
  - type: GitHub
    url: xskysharma/1-play
  - type: Download
    url: https://github.com/xskysharma/1-play/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: 1-play
    GenericName: YouTube client
    Comment: Watch YouTube without ads or an account
    Exec: bbm-tube %u
    Icon: bbm-tube
    Terminal: false
    Categories: AudioVideo
    Keywords: youtube
    MimeType: x-scheme-handler/bbm-tube
    StartupWMClass: bbm-tube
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
    X-AppImage-Payload-License: GPL-3.0
---
