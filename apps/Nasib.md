---
layout: app

permalink: /Nasib/
description: "Keeps Windscribe connected from networks that block most of it."
license: "MIT"

icons:
  - Nasib/icons/scalable/nasib.svg

screenshots:
  - Nasib/screenshot.png

authors:
  - name: "ArefMozafari"
    url: "https://github.com/ArefMozafari"

links:
  - type: GitHub
    url: ArefMozafari/Nasib
  - type: Download
    url: https://github.com/ArefMozafari/Nasib/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Nasib
    Comment: Keeps Windscribe connected from networks that block most of it.
    Exec: nasib
    Icon: nasib
    Terminal: false
    Categories: Network
    Keywords: VPN
    StartupNotify: true
    X-AppImage-Name: Nasib
    X-AppImage-Version: 1.1.1
    X-AppImage-Arch: x86_64
    X-AppImage-Homepage: https://github.com/ArefMozafari/Nasib
    X-AppImage-UpdateURL: https://github.com/ArefMozafari/Nasib
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|ArefMozafari|Nasib|latest|Nasib-*-linux-x64.AppImage.zsync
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
