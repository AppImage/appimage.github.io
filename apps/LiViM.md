---
layout: app

permalink: /LiViM/
description: "Live video motion and color magnification"
license: "AGPL-3.0-or-later"

icons:
  - LiViM/icons/128x128/livim.png
screenshots:
- https://raw.githubusercontent.com/tschnz/Live-Video-Magnification/main/img/livim_light.png

authors:
  - name: "tschnz"
    url: "https://github.com/tschnz"

links:
  - type: GitHub
    url: tschnz/Live-Video-Magnification
  - type: Download
    url: https://github.com/tschnz/Live-Video-Magnification/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: LiViM
    GenericName: Video Motion Magnification
    Comment: Live video motion and color magnification
    Exec: livim
    Icon: livim
    Terminal: false
    Categories: AudioVideo
    X-AppImage-Version: 0.2.0
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|tschnz|Live-Video-Magnification|latest|LiViM-*-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: AGPL-3.0
---
