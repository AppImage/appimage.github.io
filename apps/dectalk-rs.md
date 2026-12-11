---
layout: app

permalink: /dectalk-rs/
description: "Read text aloud with the DECtalk 4.60 voices"
license: "GPL-3.0"

icons:
  - dectalk-rs/icons/128x128/dectalk-gui.png

screenshots:
  - dectalk-rs/screenshot.png

authors:
  - name: "wagwan-piffting-blud"
    url: "https://github.com/wagwan-piffting-blud"

links:
  - type: GitHub
    url: wagwan-piffting-blud/dectalk-rs
  - type: Download
    url: https://github.com/wagwan-piffting-blud/dectalk-rs/releases

desktop:
  Desktop Entry:
    Categories: Utility
    Comment: Read text aloud with the DECtalk 4.60 voices
    Exec: dectalk-gui
    StartupWMClass: dectalk-gui
    Icon: dectalk-gui
    Name: DECTalk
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
    X-AppImage-Payload-License: GPL-3.0
---
