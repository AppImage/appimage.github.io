---
layout: app

permalink: /DozerEncore/
description: "A PC port of Blast Corps (needs your own ROM)"
license: "AGPL-3.0"

icons:
  - DozerEncore/icons/512x512/dozerencore.png

screenshots:
  - DozerEncore/screenshot.png

authors:
  - name: "Doridian"
    url: "https://github.com/Doridian"

links:
  - type: GitHub
    url: Doridian/DozerEncore
  - type: Download
    url: https://github.com/Doridian/DozerEncore/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: DozerEncore
    Comment: A PC port of Blast Corps (needs your own ROM)
    Exec: dozerencore %f
    Icon: dozerencore
    Categories: Game
    Terminal: false
    X-AppImage-Version: us.v11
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
    X-AppImage-Payload-License: AGPL-3.0
---
