---
layout: app

permalink: /gStone_Sound_Equaliser/
description: "Equaliser that follows the headphones in use"

icons:
  - gStone_Sound_Equaliser/icons/scalable/gstone-sound-equaliser.svg

screenshots:
  - gStone_Sound_Equaliser/screenshot.png

authors:
  - name: "gstone-apps"
    url: "https://github.com/gstone-apps"

links:
  - type: GitHub
    url: gstone-apps/gstone-sound-equaliser
  - type: Download
    url: https://github.com/gstone-apps/gstone-sound-equaliser/releases

desktop:
  Desktop Entry:
    Version: 1.0
    Type: Application
    Name: gStone Sound Equaliser
    Comment: Equaliser that follows the headphones in use
    Exec: AppRun
    Icon: gstone-sound-equaliser
    Terminal: false
    Categories: AudioVideo
    StartupNotify: true
    StartupWMClass: gstone-light-eq
    X-AppImage-Version: 1.1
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
---
