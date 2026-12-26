---
layout: app

permalink: /portemon/
description: "ROM-independent game launcher"
license: "AGPL-3.0"

icons:
  - portemon/icons/256x256/portemon.png

screenshots:
  - portemon/screenshot.png

authors:
  - name: "portemon-nitro"
    url: "https://github.com/portemon-nitro"

links:
  - type: GitHub
    url: portemon-nitro/portemon
  - type: Download
    url: https://github.com/portemon-nitro/portemon/releases

desktop:
  Desktop Entry:
    Name: Portémon Nitro
    Comment: ROM-independent game launcher
    Exec: AppRun
    Type: Application
    Categories: Game
    Terminal: false
    Icon: portemon
    NoDisplay: false
    X-AppImage-Version: 0.1.0
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: AGPL-3.0
---
