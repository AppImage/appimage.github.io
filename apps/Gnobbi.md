---
layout: app

permalink: /Gnobbi/
description: "Matrix chat client"
license: "MIT OR Apache-2.0"

icons:
  - Gnobbi/icons/128x128/net.meskatech.gnobbi.png

screenshots:
  - Gnobbi/screenshot.png

authors:
  - name: "meska"
    url: "https://github.com/meska"

links:
  - type: GitHub
    url: meska/gnobbi
  - type: Download
    url: https://github.com/meska/gnobbi/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Gnobbi
    Comment: Matrix chat client
    Exec: gnobbi %u
    Icon: net.meskatech.gnobbi
    Terminal: false
    Categories: Network
    MimeType: x-scheme-handler/matrix
    StartupWMClass: net.meskatech.gnobbi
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
    X-AppImage-Payload-License: Apache-2.0
---
