---
layout: app

permalink: /Sweep/
description: "Sweep desktop app: tray, background cleaning loop, settings and updates"
license: "Apache-2.0"

icons:
  - Sweep/icons/128x128/sweep-app.png

screenshots:
  - Sweep/screenshot.png

authors:
  - name: "jrmy-dev"
    url: "https://github.com/jrmy-dev"

links:
  - type: GitHub
    url: jrmy-dev/sweep
  - type: Download
    url: https://github.com/jrmy-dev/sweep/releases

desktop:
  Desktop Entry:
    Categories: Utility
    Comment: 'Sweep desktop app: tray, background cleaning loop, settings and updates'
    Exec: sweep-app
    StartupWMClass: sweep-app
    Icon: sweep-app
    Name: Sweep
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
    X-AppImage-Payload-License: Apache-2.0
---
