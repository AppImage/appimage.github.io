---
layout: app

permalink: /deckd/
description: "App-aware touch control surface"
license: "GPL-3.0"

icons:
  - deckd/icons/512x512/deckd.png

screenshots:
  - deckd/screenshot.png

authors:
  - name: "jonocodes"
    url: "https://github.com/jonocodes"

links:
  - type: GitHub
    url: jonocodes/deckd
  - type: Download
    url: https://github.com/jonocodes/deckd/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: deckd
    Comment: App-aware touch control surface
    Exec: deckd --open
    Icon: deckd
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
    X-AppImage-Glibc-Required: GLIBC_2.18
    X-AppImage-Payload-License: GPL-3.0
---
