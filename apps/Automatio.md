---
layout: app

permalink: /Automatio/
description: "AI agent that builds, automates and researches"
license: "LicenseRef-proprietary=https://automatio.ai/terms-of-service"

icons:
  - Automatio/icons/128x128/automatio-desktop.png

screenshots:
  - Automatio/screenshot.png

authors:
  - name: "automatio-co"
    url: "https://github.com/automatio-co"

links:
  - type: GitHub
    url: automatio-co/automatio-desktop
  - type: Download
    url: https://github.com/automatio-co/automatio-desktop/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Automatio
    Comment: AI agent that builds, automates and researches
    Exec: automatio-desktop %U
    Icon: automatio-desktop
    Terminal: false
    Categories: Office
    Keywords: AI
    MimeType: x-scheme-handler/automatio
    StartupWMClass: automatio-desktop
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
