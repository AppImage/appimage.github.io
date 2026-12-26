---
layout: app

permalink: /Paperbat/
description: "Free, 100% offline Adobe Acrobat alternative built in pure Rust"
license: "MIT"

icons:
  - Paperbat/icons/128x128/paperbat-desktop.png

screenshots:
  - Paperbat/screenshot.png

authors:
  - name: "TargetZero1"
    url: "https://github.com/TargetZero1"

links:
  - type: GitHub
    url: TargetZero1/paperbat
  - type: Download
    url: https://github.com/TargetZero1/paperbat/releases

desktop:
  Desktop Entry:
    Categories: Office
    Comment: Free, 100% offline Adobe Acrobat alternative built in pure Rust
    Exec: paperbat-desktop %F
    StartupWMClass: paperbat-desktop
    Icon: paperbat-desktop
    Name: Paperbat
    Terminal: false
    Type: Application
    MimeType: application/pdf
    X-AppImage-Homepage: https://github.com/TargetZero1/paperbat
    X-AppImage-Name: Paperbat
    X-AppImage-Version: 1.1.5
    X-AppImage-Arch: x86_64
    X-AppImage-UpdateURL: https://github.com/TargetZero1/paperbat
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|TargetZero1|paperbat|latest|Paperbat_*_amd64.AppImage.zsync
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
