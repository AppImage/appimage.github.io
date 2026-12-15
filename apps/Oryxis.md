---
layout: app

permalink: /Oryxis/
description: "Modern SSH client built in Rust"
license: "AGPL-3.0"

icons:
  - Oryxis/icons/256x256/oryxis.png

screenshots:
  - Oryxis/screenshot.png

authors:
  - name: "wilsonglasser"
    url: "https://github.com/wilsonglasser"

links:
  - type: GitHub
    url: wilsonglasser/oryxis
  - type: Download
    url: https://github.com/wilsonglasser/oryxis/releases

desktop:
  Desktop Entry:
    Name: Oryxis
    Comment: Modern SSH client built in Rust
    Exec: oryxis %u
    Icon: oryxis
    Terminal: false
    Type: Application
    Categories: Network
    Keywords: ssh
    MimeType: x-scheme-handler/oryxis
    StartupWMClass: oryxis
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
    X-AppImage-Payload-License: AGPL-3.0
---
