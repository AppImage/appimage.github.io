---
layout: app

permalink: /Yoink/
description: "Download high-fidelity video and audio"
license: "AGPL-3.0"

icons:
  - Yoink/icons/512x512/yoink.png

screenshots:
  - Yoink/screenshot.png

authors:
  - name: "ayozetr"
    url: "https://github.com/ayozetr"

links:
  - type: GitHub
    url: ayozetr/yoink-app
  - type: Download
    url: https://github.com/ayozetr/yoink-app/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Yoink
    GenericName: Media Downloader
    Comment: Download high-fidelity video and audio
    Exec: yoink-desktop %u
    Icon: yoink
    Terminal: false
    Categories: AudioVideo
    MimeType: x-scheme-handler/yoink
    StartupWMClass: Yoink
    Keywords: download
    X-AppImage-Version: 5.1.1
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: AGPL-3.0
---
