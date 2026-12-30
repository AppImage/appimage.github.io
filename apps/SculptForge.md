---
layout: app

permalink: /SculptForge/
description: "Sculpt 3D models and send them to game engines"
license: "GPL-3.0-or-later"

icons:
  - SculptForge/icons/128x128/org.sculptforge.SculptForge.png
screenshots:
- https://sculptforge.app/media/screenshot-showcase.jpg

authors:
  - name: "islandmed"
    url: "https://github.com/islandmed"

links:
  - type: GitHub
    url: islandmed/SculptForge
  - type: Download
    url: https://github.com/islandmed/SculptForge/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: SculptForge
    GenericName: Digital Sculpting
    Comment: Sculpt 3D models and send them to game engines
    Exec: sculptforge %f
    Icon: org.sculptforge.SculptForge
    Terminal: false
    Categories: Graphics
    Keywords: sculpt
    MimeType: model/obj
    StartupWMClass: sculptforge
    X-AppImage-Version: 0.16.27
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|islandmed|SculptForge|latest|SculptForge-*-x86_64.AppImage.zsync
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
