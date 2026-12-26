---
layout: app

permalink: /Spotify_TV/
description: "Independent TV and controller interface for Linux"
license: "MIT"

icons:
  - Spotify_TV/icons/scalable/spotify-tv-linux.svg

screenshots:
  - Spotify_TV/screenshot.png

authors:
  - name: "SteamDeckConsoleAPPS"
    url: "https://github.com/SteamDeckConsoleAPPS"

links:
  - type: GitHub
    url: SteamDeckConsoleAPPS/Spotify-TV-Linux
  - type: Download
    url: https://github.com/SteamDeckConsoleAPPS/Spotify-TV-Linux/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Spotify TV Linux
    Comment: Independent TV and controller interface for Linux
    Exec: spotify-tv-linux
    Icon: spotify-tv-linux
    Categories: AudioVideo
    Terminal: false
    StartupWMClass: spotify-tv-linux
    X-AppImage-Version: 0.1.0-preview.2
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
    X-AppImage-Payload-License: MIT
---
