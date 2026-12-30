---
layout: app

permalink: /Cuebot/
description: "Streaming automation: actions, triggers, Twitch, OBS and text-to-speech"
license: "MIT"

icons:
  - Cuebot/icons/256x256/io.github.cuebot.Cuebot.png

screenshots:
  - Cuebot/screenshot.png

authors:
  - name: "TechDaddyKB"
    url: "https://github.com/TechDaddyKB"

links:
  - type: GitHub
    url: TechDaddyKB/cuebot
  - type: Download
    url: https://github.com/TechDaddyKB/cuebot/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Cuebot
    Comment: 'Streaming automation: actions, triggers, Twitch, OBS and text-to-speech'
    Exec: cuebot
    Icon: io.github.cuebot.Cuebot
    Categories: AudioVideo
    Keywords: stream
    Terminal: false
    StartupWMClass: io.github.cuebot.Cuebot.AppImage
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
    X-AppImage-Glibc-Required: GLIBC_2.38
    X-AppImage-Payload-License: MIT
---
