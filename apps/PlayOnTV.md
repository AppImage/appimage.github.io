---
layout: app

permalink: /PlayOnTV/
description: "10-foot TV launcher with remote, gamepad, and PWA support"
license: "CC0-1.0"

icons:
  - PlayOnTV/icons/scalable/playontv.svg

screenshots:
  - PlayOnTV/screenshot.png

authors:
  - name: "nightranger73"
    url: "https://github.com/nightranger73"

links:
  - type: GitHub
    url: nightranger73/PlayOnTV
  - type: Download
    url: https://github.com/nightranger73/PlayOnTV/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: PlayOnTV
    Comment: 10-foot TV launcher with remote, gamepad, and PWA support
    Exec: playontv
    Icon: playontv
    Terminal: false
    Categories: AudioVideo
    Keywords: tv
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|nightranger73|PlayOnTV|latest|PlayOnTV-*-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: CC0-1.0
---
