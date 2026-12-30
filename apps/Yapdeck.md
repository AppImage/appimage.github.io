---
layout: app

permalink: /Yapdeck/
description: "Free soundboard and real-time voice changer"
license: "GPL-3.0"

icons:
  - Yapdeck/icons/128x128/yapdeck.png

screenshots:
  - Yapdeck/screenshot.png

authors:
  - name: "Maxi23-1"
    url: "https://github.com/Maxi23-1"

links:
  - type: GitHub
    url: Maxi23-1/yapdeck
  - type: Download
    url: https://github.com/Maxi23-1/yapdeck/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Yapdeck
    GenericName: Soundboard
    Comment: Free soundboard and real-time voice changer
    Exec: yapdeck %F
    Icon: yapdeck
    Terminal: false
    MimeType: application/x-yapdeck-collection
    Categories: AudioVideo
    Keywords: soundboard
    StartupWMClass: yapdeck
    Actions: stop
  Desktop Action stop:
    Name: Stop all sounds
    Exec: yapdeck --stop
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
