---
layout: app

permalink: /Amplitude_Soundboard/
description: "A sleek soundboard"
license: "GPLv3"

icons:
  - Amplitude_Soundboard/icons/1024x1024/icn.png
screenshots:
- https://github.com/dan0v/AmplitudeSoundboard/raw/master/docs/assets/img/MainGrid.png

authors:
  - name: "dan0v"
    url: "https://github.com/dan0v"

links:
  - type: GitHub
    url: dan0v/AmplitudeSoundboard
  - type: Download
    url: https://github.com/dan0v/AmplitudeSoundboard/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Amplitude Soundboard
    Comment: A sleek soundboard
    Icon: icn
    Exec: amplitude_soundboard
    Categories: Audio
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: amplitude_soundboard
  Name:
    C: Amplitude Soundboard
  Summary:
    C: A sleek soundboard
  Description:
    C: >-
      <p>A sleek soundboard.</p>
  ProjectLicense: GPLv3
  Url:
    homepage: https://git.dan0v.com/AmplitudeSoundboard
  Launchable:
    desktop-id:
    - amplitude_soundboard.desktop
  Screenshots:
  - default: true
    thumbnails: []
    source-image:
      url: https://github.com/dan0v/AmplitudeSoundboard/raw/master/docs/assets/img/MainGrid.png
      lang: C
---
