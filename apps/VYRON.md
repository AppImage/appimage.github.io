---
layout: app

permalink: /VYRON/
description: "Manage many Linux servers over SSH"
license: "MIT"

icons:
  - VYRON/icons/128x128/vyron-app.png

screenshots:
  - VYRON/screenshot.png

authors:
  - name: "h-a-r-s-h-s-r-a-h"
    url: "https://github.com/h-a-r-s-h-s-r-a-h"

links:
  - type: GitHub
    url: h-a-r-s-h-s-r-a-h/vyron
  - type: Download
    url: https://github.com/h-a-r-s-h-s-r-a-h/vyron/releases

desktop:
  Desktop Entry:
    Categories: Development
    Comment: Manage many Linux servers over SSH
    Exec: vyron-app
    StartupWMClass: vyron-app
    Icon: vyron-app
    Name: VYRON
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
    X-AppImage-Payload-License: MIT
---
