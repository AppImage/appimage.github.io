---
layout: app

permalink: /CryptoUpload/
description: "Zero-knowledge encrypted vault and cloud backup"
license: "GPL-3.0"

icons:
  - CryptoUpload/icons/128x128/cryptoupload-desktop.png

screenshots:
  - CryptoUpload/screenshot.png

authors:
  - name: "cryptoupload"
    url: "https://github.com/cryptoupload"

links:
  - type: GitHub
    url: cryptoupload/CryptoUpload
  - type: Download
    url: https://github.com/cryptoupload/CryptoUpload/releases

desktop:
  Desktop Entry:
    Categories: Utility
    Comment: Zero-knowledge encrypted vault and cloud backup
    Exec: cryptoupload-desktop
    StartupWMClass: cryptoupload-desktop
    Icon: cryptoupload-desktop
    Name: CryptoUpload
    Terminal: false
    Type: Application
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|cryptoupload|CryptoUpload|latest|CryptoUpload_*_amd64.AppImage.zsync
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
