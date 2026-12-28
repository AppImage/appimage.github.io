---
layout: app

permalink: /Pomodorum/
description: "Temporizador de enfoque profundo, agenda diaria y analítica local-first"
license: "AGPL-3.0"

icons:
  - Pomodorum/icons/128x128/pomodorum-client-tauri.png

screenshots:
  - Pomodorum/screenshot.png

authors:
  - name: "makrron"
    url: "https://github.com/makrron"

links:
  - type: GitHub
    url: makrron/pomodorum
  - type: Download
    url: https://github.com/makrron/pomodorum/releases

desktop:
  Desktop Entry:
    Categories: Office
    Comment: Temporizador de enfoque profundo, agenda diaria y analítica local-first
    Exec: pomodorum-client-tauri
    StartupWMClass: pomodorum-client-tauri
    Icon: pomodorum-client-tauri
    Name: Pomodorum
    Terminal: false
    Type: Application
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
