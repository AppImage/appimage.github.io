---
layout: app

permalink: /Appy_Music/
description: "Plays your music, YouTube Music and free lossless recordings, and mixes one song into the next. Free software under the GNU GPL v3."
license: "GPL-3.0"

icons:
  - Appy_Music/icons/128x128/appy-music.png

screenshots:
  - Appy_Music/screenshot.png

authors:
  - name: "Velqoradevs"
    url: "https://github.com/Velqoradevs"

links:
  - type: GitHub
    url: Velqoradevs/appy-music
  - type: Download
    url: https://github.com/Velqoradevs/appy-music/releases

desktop:
  Desktop Entry:
    Name: Appy Music
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: appy-music
    StartupWMClass: appy-music
    X-AppImage-Version: 1.1.0
    GenericName: Music Player
    Comment: Plays your music, YouTube Music and free lossless recordings, and mixes
      one song into the next. Free software under the GNU GPL v3.
    Keywords: music
    StartupNotify: true
    Categories: AudioVideo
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"@bitchord/desktop","private":true,"version":"1.1.0","description":"Appy Music for Windows, macOS and Linux","author":"Appy Music, Kushagra Singh and contributors","productName":"Appy Music","desktopName":"appy-music.desktop","license":"GPL-3.0-only","homepage":"https://velqoradevs.github.io/appy-music/","main":"out/main.cjs"}
---
