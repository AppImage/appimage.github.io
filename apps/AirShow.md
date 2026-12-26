---
layout: app

permalink: /AirShow/
description: "Receive screen mirroring via AirPlay, Google Cast, Miracast and DLNA"
license: "GPL-3.0"

icons:
  - AirShow/icons/512x512/airshow.png

screenshots:
  - AirShow/screenshot.png

authors:
  - name: "zitlem"
    url: "https://github.com/zitlem"

links:
  - type: GitHub
    url: zitlem/AirShow
  - type: Download
    url: https://github.com/zitlem/AirShow/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: AirShow
    GenericName: Screen Mirroring Receiver
    Comment: Receive screen mirroring via AirPlay, Google Cast, Miracast and DLNA
    Exec: airshow
    Icon: airshow
    Categories: AudioVideo
    Terminal: false
    X-AppImage-Version: v0.2.0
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
    X-AppImage-Payload-License: GPL-3.0
---
