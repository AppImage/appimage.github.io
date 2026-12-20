---
layout: app

permalink: /Sidelight/
description: "Sideload apps and keep them refreshed"
license: "GPL-3.0-only"

icons:
  - Sidelight/icons/128x128/io.github.second-light.Sidelight.png
screenshots:
- https://raw.githubusercontent.com/second-light/sidelight/refs/heads/main/.github/images/install-dark.png

authors:
  - name: "second-light"
    url: "https://github.com/second-light"

links:
  - type: GitHub
    url: second-light/sidelight
  - type: Download
    url: https://github.com/second-light/sidelight/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.0
    Name: Sidelight
    Comment: Sideload apps and keep them refreshed
    Exec: sidelight
    Icon: io.github.second-light.Sidelight
    StartupWMClass: io.github.second-light.Sidelight
    Terminal: false
    Categories: Utility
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
