---
layout: app

permalink: /ZBQ/
description: "Hi-fi player for Qobuz, local files and media servers"
license: "MIT"

icons:
  - ZBQ/icons/128x128/lol.zbq.ZBQ.png

screenshots:
  - ZBQ/screenshot.png

authors:
  - name: "matthewprince"
    url: "https://github.com/matthewprince"

links:
  - type: GitHub
    url: matthewprince/zbq
  - type: Download
    url: https://github.com/matthewprince/zbq/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: ZBQ
    GenericName: Music Player
    Comment: Hi-fi player for Qobuz, local files and media servers
    Exec: zbq %U
    Icon: lol.zbq.ZBQ
    Terminal: false
    Categories: AudioVideo
    Keywords: music
    MimeType: x-scheme-handler/zbq
    StartupWMClass: zbq
    StartupNotify: true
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
