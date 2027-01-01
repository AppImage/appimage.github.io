---
layout: app

permalink: /SlimStudio/
description: "Lightweight companion IDE: read, review, run and ship the code AI writes"
license: "Apache-2.0"

icons:
  - SlimStudio/icons/128x128/slimstudio.png

screenshots:
  - SlimStudio/screenshot.png

authors:
  - name: "baymax-teams"
    url: "https://github.com/baymax-teams"

links:
  - type: GitHub
    url: baymax-teams/slimstudio
  - type: Download
    url: https://github.com/baymax-teams/slimstudio/releases

desktop:
  Desktop Entry:
    Categories: Development
    Comment: 'Lightweight companion IDE: read, review, run and ship the code AI writes'
    Exec: slimstudio %U
    StartupWMClass: slimstudio
    Icon: slimstudio
    Name: SlimStudio
    Terminal: false
    Type: Application
    MimeType: text/plain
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
    X-AppImage-Payload-License: Apache-2.0
---
