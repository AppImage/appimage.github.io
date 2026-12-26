---
layout: app

permalink: /Sous_Chef/
description: "Sous Chef: a local, agent-driven video editor for screen-recorded YouTube videos."
license: "MIT"

icons:
  - Sous_Chef/icons/512x512/sous-chef.png

screenshots:
  - Sous_Chef/screenshot.png

authors:
  - name: "tonbistudio"
    url: "https://github.com/tonbistudio"

links:
  - type: GitHub
    url: tonbistudio/sous-chef
  - type: Download
    url: https://github.com/tonbistudio/sous-chef/releases

desktop:
  Desktop Entry:
    Name: Sous Chef
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: sous-chef
    StartupWMClass: Sous Chef
    X-AppImage-Version: 1.0.0
    Comment: 'Sous Chef: a local, agent-driven video editor for screen-recorded YouTube
      videos.'
    Categories: AudioVideo
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.28
    X-AppImage-Payload-License: MIT
---
