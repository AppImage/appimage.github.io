---
layout: app

permalink: /Pecule/
description: "All your household's finances, in a vault that belongs to you"
license: "AGPL-3.0"

icons:
  - Pecule/icons/128x128/pecule.png

screenshots:
  - Pecule/screenshot.png

authors:
  - name: "Enki-Engineer"
    url: "https://github.com/Enki-Engineer"

links:
  - type: GitHub
    url: Enki-Engineer/pecule
  - type: Download
    url: https://github.com/Enki-Engineer/pecule/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Pécule
    Comment: All your household's finances, in a vault that belongs to you
    Comment[fr]: Toutes les finances de ton foyer, dans un coffre qui t'appartient
    Comment[de]: Alle Finanzen deines Haushalts, in einem Tresor, der dir gehört
    Comment[it]: Tutte le finanze della tua famiglia, in una cassaforte che ti appartiene
    Comment[es]: Todas las finanzas de tu hogar, en una caja fuerte que te pertenece
    Exec: pecule %U
    Icon: pecule
    Categories: Office
    Terminal: false
    StartupNotify: true
    StartupWMClass: pecule
    MimeType: x-scheme-handler/pecule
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
    X-AppImage-Payload-License: AGPL-3.0
---
