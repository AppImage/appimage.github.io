---
layout: app

permalink: /Ransack/
description: "Find files by name or contents"
license: "GPL-3.0"

icons:
  - Ransack/icons/scalable/ransack.svg

screenshots:
  - Ransack/screenshot.png

authors:
  - name: "a-kurczyn"
    url: "https://github.com/a-kurczyn"

links:
  - type: GitHub
    url: a-kurczyn/ransack
  - type: Download
    url: https://github.com/a-kurczyn/ransack/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Ransack
    Comment: Find files by name or contents
    Exec: ransack %f
    Icon: ransack
    Categories: Utility
    Terminal: false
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
