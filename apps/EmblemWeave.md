---
layout: app

permalink: /EmblemWeave/
description: "Play Fire Emblem: Fortune's Weave with the native Linux engine"
license: "GPL-3.0"

icons:
  - EmblemWeave/icons/128x128/emblemweave.png

screenshots:
  - EmblemWeave/screenshot.png

authors:
  - name: "XiONDiGiTaL"
    url: "https://github.com/XiONDiGiTaL"

links:
  - type: GitHub
    url: XiONDiGiTaL/EmblemWeave
  - type: Download
    url: https://github.com/XiONDiGiTaL/EmblemWeave/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.0
    Name: EmblemWeave
    GenericName: 'Fire Emblem: Fortune''s Weave launcher'
    Comment: 'Play Fire Emblem: Fortune''s Weave with the native Linux engine'
    Exec: emblemweave %U
    TryExec: emblemweave
    Icon: emblemweave
    Terminal: false
    Categories: Game
    Keywords: Fire Emblem
    StartupNotify: true
    StartupWMClass: EmblemWeave
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|XiONDiGiTaL|EmblemWeave|latest-all|EmblemWeave-*-x86_64.AppImage.zsync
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
