---
layout: app

permalink: /py-slowdown/
description: "Play audio slower or faster without changing its pitch, with a waveform and bookmarks"
license: "GPL-3.0"

icons:
  - py-slowdown/icons/scalable/py-slowdown.svg

screenshots:
  - py-slowdown/screenshot.png

authors:
  - name: "nivaca"
    url: "https://github.com/nivaca"

links:
  - type: GitHub
    url: nivaca/py-slowdown
  - type: Download
    url: https://github.com/nivaca/py-slowdown/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.0
    Name: py-slowdown
    GenericName: Music practice player
    GenericName[es]: Reproductor para practicar música
    Comment: Play audio slower or faster without changing its pitch, with a waveform
      and bookmarks
    Comment[es]: Reproducir audio más lento o más rápido sin cambiar su altura, con
      forma de onda y marcadores
    Keywords: audio
    Keywords[es]: audio
    Categories: AudioVideo
    Icon: py-slowdown
    Exec: py-slowdown %f
    MimeType: audio/mpeg
    Terminal: false
    StartupNotify: true
    StartupWMClass: py-slowdown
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
