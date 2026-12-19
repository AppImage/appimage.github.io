---
layout: app

permalink: /AssetStudio/
description: "Unity asset viewer and extractor"
license: "MIT"

icons:
  - AssetStudio/icons/256x256/as.png

screenshots:
  - AssetStudio/screenshot.png

authors:
  - name: "GustavoMartins123"
    url: "https://github.com/GustavoMartins123"

links:
  - type: GitHub
    url: GustavoMartins123/AssetStudio
  - type: Download
    url: https://github.com/GustavoMartins123/AssetStudio/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: AssetStudio
    Comment: Unity asset viewer and extractor
    Exec: AssetStudio.Avalonia %F
    Icon: as
    Terminal: false
    Categories: Development
    StartupWMClass: AssetStudio.Avalonia
    MimeType: application/octet-stream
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
    X-AppImage-Payload-License: MIT
---
