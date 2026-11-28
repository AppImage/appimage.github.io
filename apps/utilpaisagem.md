---
layout: app

permalink: /utilpaisagem/
description: "Photoscenery tool for FlightGear"
license: "BSD-3-Clause"

icons:
  - utilpaisagem/icons/128x128/utilpaisagem.png

screenshots:
  - utilpaisagem/screenshot.png

authors:
  - name: "leandroarndt"
    url: "https://github.com/leandroarndt"

links:
  - type: GitHub
    url: leandroarndt/util-paisagem
  - type: Download
    url: https://github.com/leandroarndt/util-paisagem/releases

desktop:
  Desktop Entry:
    StartupWMClass: Util_paisagem
    Type: Application
    Name: Útil paisagem
    Comment: Photoscenery tool for FlightGear
    Exec: Util_paisagem
    Icon: utilpaisagem
    Categories: Game
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|leandroarndt|util-paisagem|latest|Util_paisagem-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: BSD-3-Clause
---
