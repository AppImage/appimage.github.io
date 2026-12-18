---
layout: app

permalink: /Boreal/
description: "A fast, native SSH client and terminal"
license: "MIT"

icons:
  - Boreal/icons/256x256/platty.png

screenshots:
  - Boreal/screenshot.png

authors:
  - name: "northlighthq"
    url: "https://github.com/northlighthq"

links:
  - type: GitHub
    url: northlighthq/boreal
  - type: Download
    url: https://github.com/northlighthq/boreal/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Platty
    GenericName: SSH Client
    Comment: A fast, native SSH client and terminal
    Exec: platty
    Icon: platty
    Terminal: false
    Categories: Network
    Keywords: ssh
    X-AppImage-Version: 0.1.1-dev.preview.7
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
    X-AppImage-Payload-License: MIT
---
