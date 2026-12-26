---
layout: app

permalink: /py-metronome/
description: "A metronome with accents, subdivisions, tap tempo and animations"
license: "GPL-3.0"

icons:
  - py-metronome/icons/scalable/py-metronome.svg

screenshots:
  - py-metronome/screenshot.png

authors:
  - name: "nivaca"
    url: "https://github.com/nivaca"

links:
  - type: GitHub
    url: nivaca/py-metronome
  - type: Download
    url: https://github.com/nivaca/py-metronome/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.0
    Name: py-metronome
    GenericName: Metronome
    GenericName[es]: Metrónomo
    Comment: A metronome with accents, subdivisions, tap tempo and animations
    Comment[es]: Un metrónomo con acentos, subdivisiones, tempo marcado a golpes y animaciones
    Keywords: tempo
    Keywords[es]: tempo
    Categories: AudioVideo
    Icon: py-metronome
    Exec: py-metronome
    Terminal: false
    StartupNotify: true
    StartupWMClass: py-metronome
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
    X-AppImage-Payload-License: GPL-3.0
---
