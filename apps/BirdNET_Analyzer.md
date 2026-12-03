---
layout: app

permalink: /BirdNET_Analyzer/
description: "Identify bird sounds in audio recordings with BirdNET"
license: "MIT"

icons:
  - BirdNET_Analyzer/icons/128x128/birdnet-analyzer.png

screenshots:
  - BirdNET_Analyzer/screenshot.png

authors:
  - name: "birdnet-team"
    url: "https://github.com/birdnet-team"

links:
  - type: GitHub
    url: birdnet-team/BirdNET-Analyzer
  - type: Download
    url: https://github.com/birdnet-team/BirdNET-Analyzer/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: BirdNET-Analyzer
    Comment: Identify bird sounds in audio recordings with BirdNET
    Exec: birdnet-analyzer-gui
    Icon: birdnet-analyzer
    Terminal: false
    Categories: AudioVideo
    Keywords: bird
    StartupWMClass: BirdNET-Analyzer-GUI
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
