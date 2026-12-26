---
layout: app

permalink: /SONE/
description: "Native TIDAL client for Linux — modern UI, bit-perfect lossless FLAC and Hi-Res audio"
license: "GPL-3.0-only"

icons:
  - SONE/icons/128x128/io.github.lullabyX.sone.png
screenshots:
- https://raw.githubusercontent.com/lullabyX/sone/master/data/sone_drawer_metainfo.png

authors:
  - name: "lullabyX"
    url: "https://github.com/lullabyX"

links:
  - type: GitHub
    url: lullabyX/sone
  - type: Download
    url: https://github.com/lullabyX/sone/releases

desktop:
  Desktop Entry:
    Name: SONE
    Comment: Native TIDAL client for Linux — modern UI, bit-perfect lossless FLAC and
      Hi-Res audio
    Categories: AudioVideo
    Exec: sone %u
    MimeType: x-scheme-handler/tidal
    Icon: io.github.lullabyX.sone
    Terminal: false
    Type: Application
    StartupWMClass: sone
    GenericName: TIDAL Music Client
    StartupNotify: true
    Keywords: tidal
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|lullabyX|sone|latest|SONE_*_x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: GPL-3.0
---
