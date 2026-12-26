---
layout: app

permalink: /Uzumaki/
description: "A Rust, GPU-rendered frontend for Apple Music"
license: "GPL-3.0"

icons:
  - Uzumaki/icons/128x128/io.github.hanami117.uzumaki.png

screenshots:
  - Uzumaki/screenshot.png

authors:
  - name: "hanami117"
    url: "https://github.com/hanami117"

links:
  - type: GitHub
    url: hanami117/uzumaki
  - type: Download
    url: https://github.com/hanami117/uzumaki/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Uzumaki
    GenericName: Music Player
    Comment: A Rust, GPU-rendered frontend for Apple Music
    Exec: uzumaki
    Icon: io.github.hanami117.uzumaki
    Terminal: false
    Categories: AudioVideo
    Keywords: music
    StartupWMClass: io.github.hanami117.uzumaki
    StartupNotify: true
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|hanami117|uzumaki|latest|Uzumaki-x86_64.AppImage.zsync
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
