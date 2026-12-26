---
layout: app

permalink: /Gitsu/
description: "Gitsu — ultra-fast Git desktop client"
license: "MIT"

icons:
  - Gitsu/icons/128x128/gitsu-app.png

screenshots:
  - Gitsu/screenshot.png

authors:
  - name: "jrmy-dev"
    url: "https://github.com/jrmy-dev"

links:
  - type: GitHub
    url: jrmy-dev/gitsu
  - type: Download
    url: https://github.com/jrmy-dev/gitsu/releases

desktop:
  Desktop Entry:
    Categories: Development
    Comment: Gitsu — ultra-fast Git desktop client
    Exec: gitsu-app %U
    StartupWMClass: gitsu-app
    Icon: gitsu-app
    Name: Gitsu
    Terminal: false
    Type: Application
    MimeType: x-scheme-handler/gitsu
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
