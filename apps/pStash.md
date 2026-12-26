---
layout: app

permalink: /pStash/
description: "Native Molecular Biology & Plasmid Cloning IDE"
license: "MIT"

icons:
  - pStash/icons/128x128/pstash-desktop.png

screenshots:
  - pStash/screenshot.png

authors:
  - name: "jameshyojaelee"
    url: "https://github.com/jameshyojaelee"

links:
  - type: GitHub
    url: jameshyojaelee/pStash
  - type: Download
    url: https://github.com/jameshyojaelee/pStash/releases

desktop:
  Desktop Entry:
    Categories: Development
    Comment: Native Molecular Biology & Plasmid Cloning IDE
    Exec: pstash-desktop %U
    StartupWMClass: pstash-desktop
    Icon: pstash-desktop
    Name: pStash
    Terminal: false
    Type: Application
    MimeType: application/vnd.pstash.construct+json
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
    X-AppImage-Payload-License: MIT
---
