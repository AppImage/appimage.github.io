---
layout: app

permalink: /Riflay/
description: "Your own music and YouTube Music, with hi-fi audio"
license: "AGPL-3.0"

icons:
  - Riflay/icons/256x256/riflay.png

screenshots:
  - Riflay/screenshot.png

authors:
  - name: "Araryarch67"
    url: "https://github.com/Araryarch67"

links:
  - type: GitHub
    url: Araryarch67/Riflay
  - type: Download
    url: https://github.com/Araryarch67/Riflay/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Riflay
    GenericName: Music Player
    Comment: Your own music and YouTube Music, with hi-fi audio
    Exec: riflay %U
    Icon: riflay
    Terminal: false
    Categories: AudioVideo
    Keywords: music
    StartupWMClass: dev.riflay.riflay
    MimeType: x-scheme-handler/riflay
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Araryarch67|Riflay|latest|Riflay-x86_64.AppImage.zsync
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
