---
layout: app

permalink: /Coldplate/
description: "Fan and pump control for water-cooled computers"
license: "GPL-3.0-or-later"

icons:
  - Coldplate/icons/scalable/io.github.sknowledge1.Coldplate.svg

screenshots:
  - Coldplate/screenshot.png

authors:
  - name: "sknowledge1"
    url: "https://github.com/sknowledge1"

links:
  - type: GitHub
    url: sknowledge1/Coldplate
  - type: Download
    url: https://github.com/sknowledge1/Coldplate/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Coldplate
    GenericName: Cooling Control
    Comment: Fan and pump control for water-cooled computers
    Exec: coldplate
    Icon: io.github.sknowledge1.Coldplate
    Terminal: false
    Categories: System
    Keywords: fan
    StartupWMClass: io.github.sknowledge1.Coldplate
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|sknowledge1|Coldplate|latest-all|Coldplate-x86_64.AppImage.zsync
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
