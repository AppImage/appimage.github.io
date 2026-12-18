---
layout: app

permalink: /MotlySCL/
description: "Ultra-lightweight pure Native Rust SoundCloud desktop client"
license: "GPL-3.0-only"

icons:
  - MotlySCL/icons/256x256/motly-scl.png
screenshots:
- https://raw.githubusercontent.com/motly-suana/MotlySCL/main/docs/showcase-hero.png

authors:
  - name: "motly-suana"
    url: "https://github.com/motly-suana"

links:
  - type: GitHub
    url: motly-suana/MotlySCL
  - type: Download
    url: https://github.com/motly-suana/MotlySCL/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: MotlySCL
    Comment: Native SoundCloud music player
    Exec: motly-scl
    Icon: motly-scl
    Terminal: false
    Categories: AudioVideo
    StartupWMClass: motly-scl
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
    X-AppImage-Glibc-Required: GLIBC_2.30
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: org.motlysuana.MotlySCL
  Name:
    C: MotlySCL
  Summary:
    C: Ultra-lightweight pure Native Rust SoundCloud desktop client
  Description:
    C: >-
      <p>MotlySCL is a standalone SoundCloud desktop music player written in pure native Rust
            using winit, glutin, egui_glow (OpenGL), rodio/symphonia, and rustls with zero Electron or WebView2 bloat.</p>
      <p>Features include Discover charts, Related Tracks Radio, non-DRM Go+ HQ (256kbps AAC/Opus/HLS),
            10-band graphic equalizer with custom presets, AutoMix beat-sync crossfade, smart volume
            normalization, A-B loop, Sleep Timer, synced LRCLib lyrics, third-party playlist importer,
            and Secret Service credential protection.</p>
  DeveloperName:
    C: Motlysuana
  ProjectLicense: GPL-3.0-only
  Url:
    homepage: https://motlysuana.org
    bugtracker: https://github.com/motly-suana/MotlySCL/issues
  Launchable:
    desktop-id:
    - motly-scl.desktop
  Screenshots:
  - default: true
    caption:
      C: MotlySCL Liquid Glass multi-theme workspace with Discover, Playlist Importer, Synced Lyrics, and Artist Profiles
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/motly-suana/MotlySCL/main/docs/showcase-hero.png
      lang: C
  Releases:
  - version: 1.7.8
    unix-timestamp: 1796428800
  - version: 1.7.7
    unix-timestamp: 1796428800
  ContentRating:
    oars-1.1: {}
---
