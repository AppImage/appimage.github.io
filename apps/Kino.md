---
layout: app

permalink: /Kino/
description: "Desktop video and audio player using FFmpeg"
license: "MIT"

icons:
  - Kino/icons/scalable/kino.svg

screenshots:
  - Kino/screenshot.png

authors:
  - name: "PacostaStich"
    url: "https://github.com/PacostaStich"

links:
  - type: GitHub
    url: PacostaStich/kino
  - type: Download
    url: https://github.com/PacostaStich/kino/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Kino
    GenericName: Media Player
    Comment: Desktop video and audio player using FFmpeg
    Exec: kino %f
    Icon: kino
    Terminal: false
    Categories: AudioVideo
    MimeType: video/mp4
    StartupNotify: true
    StartupWMClass: kino
    X-AppImage-Version: 0.1.6
  AppImageHub:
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
