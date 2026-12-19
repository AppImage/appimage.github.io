---
layout: app

permalink: /DSH_Version_Manager/
description: "Lightweight portable version manager for DeepSeek Harness"
license: "MIT"

icons:
  - DSH_Version_Manager/icons/128x128/dsh-multiver.png

screenshots:
  - DSH_Version_Manager/screenshot.png

authors:
  - name: "K1-lihongrong"
    url: "https://github.com/K1-lihongrong"

links:
  - type: GitHub
    url: K1-lihongrong/dsh-multiver
  - type: Download
    url: https://github.com/K1-lihongrong/dsh-multiver/releases

desktop:
  Desktop Entry:
    Categories: 
    Comment: Lightweight portable version manager for DeepSeek Harness
    Exec: dsh-multiver
    StartupWMClass: dsh-multiver
    Icon: dsh-multiver
    Name: dsh-multiver
    Terminal: false
    Type: Application
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|K1-lihongrong|dsh-multiver|latest|dsh-multiver_*_amd64.AppImage.zsync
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
