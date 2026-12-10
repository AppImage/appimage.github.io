---
layout: app

permalink: /RustDLNA/
description: "Lightweight, portable DLNA Media Server"
license: "MIT"

icons:
  - RustDLNA/icons/256x256/io.github.omwardhanm.rustdlna.png
screenshots:
- https://raw.githubusercontent.com/omwardhanM/RustDLNA/v1.2.1/docs/screenshots/library.png

authors:
  - name: "omwardhanM"
    url: "https://github.com/omwardhanM"

links:
  - type: GitHub
    url: omwardhanM/RustDLNA
  - type: Download
    url: https://github.com/omwardhanM/RustDLNA/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: RustDLNA
    GenericName: DLNA Media Server
    Comment: Lightweight, portable DLNA Media Server
    Exec: rustdlna
    Icon: io.github.omwardhanm.rustdlna
    Categories: AudioVideo
    Keywords: DLNA
    StartupWMClass: rustdlna
    Terminal: false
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

appdata:
  Type: desktop-application
  ID: io.github.omwardhanm.rustdlna
  Name:
    C: RustDLNA
  Summary:
    C: Lightweight, portable DLNA Media Server
  Description:
    C: >-
      <p>A fast, lightweight, performance-oriented, portable DLNA and UPnP AV Digital Media Server written in Rust with a native
      desktop GUI.</p>
  
      <p>Stream local movies, TV shows, music, and photos over your local network to Smart TVs, VLC, Kodi, Android TV, Apple
      TV, PlayStation, and Xbox with HTTP byte-range seeking and automatic sidecar subtitles, without transcoding.</p>
  ProjectLicense: MIT
  Url:
    homepage: https://github.com/omwardhanM/RustDLNA
    bugtracker: https://github.com/omwardhanM/RustDLNA/issues
  Launchable:
    desktop-id:
    - io.github.omwardhanm.rustdlna.desktop
  Screenshots:
  - default: true
    caption:
      C: Library view with folder tree and automatic sidecar subtitle matching
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/omwardhanM/RustDLNA/v1.2.1/docs/screenshots/library.png
      lang: C
  - caption:
      C: Settings view for server port, network interface, and tray behavior
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/omwardhanM/RustDLNA/v1.2.1/docs/screenshots/settings.png
      lang: C
  Releases:
  - version: 1.2.1
    unix-timestamp: 1796774400
  - version: 1.2.0
    unix-timestamp: 1796774400
  ContentRating:
    oars-1.1: {}
---
