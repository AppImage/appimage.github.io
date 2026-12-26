---
layout: app

permalink: /AMuseic/
description: "Native Apple Music Desktop Client"
license: "Apache-2.0"

icons:
  - AMuseic/icons/scalable/com.amuseic.app.svg

screenshots:
  - AMuseic/screenshot.png

authors:
  - name: "ibratabian17"
    url: "https://github.com/ibratabian17"

links:
  - type: GitHub
    url: ibratabian17/amuseic
  - type: Download
    url: https://github.com/ibratabian17/amuseic/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.0
    Name: AMuseic
    GenericName: Music Player
    Comment: Native Apple Music Desktop Client
    Exec: AMuseic %U
    Icon: com.amuseic.app
    Terminal: false
    Categories: AudioVideo
    StartupWMClass: com.amuseic.app
    Keywords: Music
    X-AppImage-Name: AMuseic
    X-AppImage-Version: UNKNOWN
    X-AppImage-Arch: x86_64
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|ibratabian17|amuseic|latest|*x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: Apache-2.0
---
