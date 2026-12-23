---
layout: app

permalink: /Voortly_Ride/
description: "Ride virtual courses and train with compatible Bluetooth smart trainers"
license: "MIT"

icons:
  - Voortly_Ride/icons/256x256/com.nielsver.tacx_desktop.png
screenshots:
- https://voortly.com/ride/media/ride.webp

authors:
  - name: "nielsver"
    url: "https://github.com/nielsver"

links:
  - type: GitHub
    url: nielsver/voortly-ride-downloads
  - type: Download
    url: https://github.com/nielsver/voortly-ride-downloads/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Voortly Ride
    GenericName: Indoor cycling
    Comment: Ride virtual courses and train with compatible Bluetooth smart trainers
    Exec: tacx_desktop
    Icon: com.nielsver.tacx_desktop
    Terminal: false
    Categories: Game
    Keywords: tacx
    StartupNotify: true
    StartupWMClass: Com.nielsver.tacx_desktop
    X-AppImage-Version: 0.8.0-2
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
---
