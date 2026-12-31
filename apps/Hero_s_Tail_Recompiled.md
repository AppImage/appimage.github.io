---
layout: app

permalink: /Hero_s_Tail_Recompiled/
description: "Spyro: A Hero's Tail from your own Xbox disc, as a native program"
license: "GPL-3.0-or-later"

icons:
  - Hero_s_Tail_Recompiled/icons/128x128/heros-tail-recompiled.png

screenshots:
  - Hero_s_Tail_Recompiled/screenshot.png

authors:
  - name: "fthomys"
    url: "https://github.com/fthomys"

links:
  - type: GitHub
    url: fthomys/heros-tail-recompiled
  - type: Download
    url: https://github.com/fthomys/heros-tail-recompiled/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Hero's Tail Recompiled
    Comment: 'Spyro: A Hero''s Tail from your own Xbox disc, as a native program'
    Exec: heros-tail-recompiled
    Icon: heros-tail-recompiled
    Terminal: false
    Categories: Game
    StartupWMClass: io.github.fthomys.heros_tail_recompiled
    X-AppImage-Version: v1.0.1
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
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: io.github.fthomys.heros_tail_recompiled
  Name:
    C: Hero's Tail Recompiled
  Summary:
    C: 'Spyro: A Hero''s Tail from your own Xbox disc, as a native program'
  Description:
    C: >-
      <p>Hero&apos;s Tail Recompiled translates the Xbox version of Spyro: A Hero&apos;s Tail into a program for your
            computer and plays it, at higher resolutions and frame rates and with newer controllers.</p>
      <p>The game is not included. You need the image of your own disc, the European or the US
            version. The launcher prepares it once, which takes some minutes.</p>
      <p>This is not the original game but an independent project, not affiliated with or endorsed by Activision, Eurocom or
            Microsoft.</p>
  ProjectLicense: GPL-3.0-or-later
  Categories:
  - Game
  Url:
    homepage: https://github.com/fthomys/heros-tail-recompiled
    bugtracker: https://github.com/fthomys/heros-tail-recompiled/issues
  Launchable:
    desktop-id:
    - io.github.fthomys.heros_tail_recompiled.desktop
---
