---
layout: app

permalink: /Ploq/
description: "Real-time collaboration for MuseScore scores"

icons:
  - Ploq/icons/scalable/app.ploq.Ploq.svg

screenshots:
  - Ploq/screenshot.png

authors:
  - name: "specialith"
    url: "https://github.com/specialith"

links:
  - type: GitHub
    url: specialith/ploq-app
  - type: Download
    url: https://github.com/specialith/ploq-app/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.0
    Name: Ploq
    GenericName: Music notation
    Comment: Real-time collaboration for MuseScore scores
    Icon: app.ploq.Ploq
    Exec: ploq %U
    Terminal: false
    MimeType: x-scheme-handler/ploq
    Categories: AudioVideo
    Keywords: music
    StartupNotify: true
    StartupWMClass: Ploq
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
