---
layout: app

permalink: /CoD2_Unbound/
description: "Play Call of Duty 2 multiplayer with your own game files"
license: "MIT AND LicenseRef-proprietary"

icons:
  - CoD2_Unbound/icons/372x372/com.cod2unbound.App.png

screenshots:
  - CoD2_Unbound/screenshot.png

authors:
  - name: "cod2unbound"
    url: "https://github.com/cod2unbound"

links:
  - type: GitHub
    url: cod2unbound/cod2-unbound
  - type: Download
    url: https://github.com/cod2unbound/cod2-unbound/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: CoD2 Unbound
    GenericName: Multiplayer Game
    Comment: Play Call of Duty 2 multiplayer with your own game files
    Exec: cod2-unbound -- %u
    Icon: com.cod2unbound.App
    Terminal: false
    StartupWMClass: com.cod2unbound.App
    StartupNotify: false
    Categories: Game
    Keywords: CoD2
    MimeType: x-scheme-handler/cod2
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
    X-AppImage-Glibc-Required: GLIBC_2.38
    X-AppImage-Payload-License: MIT
---
