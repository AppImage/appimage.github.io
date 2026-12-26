---
layout: app

permalink: /Wolf_CE/
description: "Memory scanner and debugger for Linux"
license: "MIT"

icons:
  - Wolf_CE/icons/128x128/wolfce.png

screenshots:
  - Wolf_CE/screenshot.png

authors:
  - name: "wolfyrion"
    url: "https://github.com/wolfyrion"

links:
  - type: GitHub
    url: wolfyrion/Wolf-CE
  - type: Download
    url: https://github.com/wolfyrion/Wolf-CE/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Wolf CE
    GenericName: Memory scanner and debugger
    Comment: Memory scanner and debugger for Linux
    Exec: wolfce %f
    Icon: wolfce
    Categories: Development
    MimeType: application/x-wolfce-table
    Terminal: false
    X-AppImage-Version: 2.2.24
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
