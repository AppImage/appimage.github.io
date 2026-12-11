---
layout: app

permalink: /FireVoice/
description: "Local expressive text-to-speech and speech-to-text studio"
license: "MIT"

icons:
  - FireVoice/icons/128x128/firevoice.png
screenshots:
- https://raw.githubusercontent.com/fabwaseem/firevoice/main/docs/screenshots/appstream/speak.png

authors:
  - name: "fabwaseem"
    url: "https://github.com/fabwaseem"

links:
  - type: GitHub
    url: fabwaseem/firevoice
  - type: Download
    url: https://github.com/fabwaseem/firevoice/releases

desktop:
  Desktop Entry:
    Categories: Office
    Comment: Local expressive text-to-speech and speech-to-text studio
    Exec: firevoice
    StartupWMClass: firevoice
    Icon: firevoice
    Name: FireVoice
    Terminal: false
    Type: Application
    X-AppImage-Version: 2.0.3
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|fabwaseem|firevoice|latest|FireVoice_*_amd64.AppImage.zsync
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
