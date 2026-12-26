---
layout: app

permalink: /Diri/
description: "Run and watch coding agents"
license: "AGPL-3.0"

icons:
  - Diri/icons/128x128/diri.png

screenshots:
  - Diri/screenshot.png

authors:
  - name: "cristicretu"
    url: "https://github.com/cristicretu"

links:
  - type: GitHub
    url: cristicretu/diri
  - type: Download
    url: https://github.com/cristicretu/diri/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Diri
    Comment: Run and watch coding agents
    Exec: diri
    Icon: diri
    Terminal: false
    Categories: Development
    StartupWMClass: diri-odin
    StartupNotify: true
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: AGPL-3.0
---
