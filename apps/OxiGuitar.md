---
layout: app

permalink: /OxiGuitar/
description: "View, edit and play guitar tablature and scores"
license: "GPL-3.0-or-later AND GPL-3.0-only"

icons:
  - OxiGuitar/icons/scalable/io.github.mateusrdp.OxiGuitar.svg
screenshots:
- https://raw.githubusercontent.com/mateusrdp/oxiguitar/main/docs/readme/playing.png

authors:
  - name: "mateusrdp"
    url: "https://github.com/mateusrdp"

links:
  - type: GitHub
    url: mateusrdp/oxiguitar
  - type: Download
    url: https://github.com/mateusrdp/oxiguitar/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: OxiGuitar
    GenericName: Guitar Tablature Editor
    Comment: View, edit and play guitar tablature and scores
    Exec: oxiguitar %f
    Icon: io.github.mateusrdp.OxiGuitar
    Terminal: false
    Categories: AudioVideo
    MimeType: application/x-gtp
    Keywords: guitar
    StartupWMClass: io.github.mateusrdp.OxiGuitar
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|mateusrdp|oxiguitar|latest-all|OxiGuitar-*-x86_64.AppImage.zsync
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
