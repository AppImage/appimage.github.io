---
layout: app

permalink: /Soulbeet/
description: "Music studio, library manager, and offline-first desktop player"
license: "MIT"

icons:
  - Soulbeet/icons/scalable/org.soulbeet.Desktop.svg

screenshots:
  - Soulbeet/screenshot.png

authors:
  - name: "terry90"
    url: "https://github.com/terry90"

links:
  - type: GitHub
    url: terry90/soulbeet
  - type: Download
    url: https://github.com/terry90/soulbeet/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Soulbeet
    GenericName: Music Studio & Player
    Comment: Refined Midnight Studio offline-first music player & discovery workbench
    Exec: soulbeet-desktop %U
    Icon: org.soulbeet.Desktop
    Terminal: false
    Categories: AudioVideo
    Keywords: Music
    StartupNotify: true
    StartupWMClass: soulbeet-desktop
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
  ID: org.soulbeet.Desktop
  Name:
    C: Soulbeet
  Summary:
    C: Music studio, library manager, and offline-first desktop player
  Description:
    C: >-
      <p>Soulbeet is a native desktop music player and library workbench for self-hosted
            music collections. Stream lossless and lossy audio from your server with gapless
            playback and ReplayGain, download tracks and albums for offline listening, explore
            Daily Mixes and tailored recommendations, and manage your library from one window.</p>
      <ul>
        <li>Gapless audio playback with ReplayGain and lossless codec support</li>
        <li>Offline library caching with background sync</li>
        <li>Floating always-on-top mini-player and system media key controls</li>
        <li>Personalized mixes, playlists, and library discovery</li>
      </ul>
  ProjectLicense: MIT
  Categories:
  - AudioVideo
  - Audio
  - Player
  Keywords:
    C:
    - music
    - audio
    - player
    - flac
    - navidrome
    - subsonic
  Url:
    homepage: https://github.com/terry90/soulbeet
    bugtracker: https://github.com/terry90/soulbeet/issues
  Launchable:
    desktop-id:
    - org.soulbeet.Desktop.desktop
  Provides:
    binaries:
    - soulbeet-desktop
  ContentRating:
    oars-1.1: {}
---
