---
layout: app

permalink: /The_Found_Expedition/
description: "Pitfall: The Lost Expedition from your own Xbox disc, as a native program"
license: "GPL-3.0-or-later"

icons:
  - The_Found_Expedition/icons/256x256/the-found-expedition.png

screenshots:
  - The_Found_Expedition/screenshot.png

authors:
  - name: "fthomys"
    url: "https://github.com/fthomys"

links:
  - type: GitHub
    url: fthomys/the-found-expedition
  - type: Download
    url: https://github.com/fthomys/the-found-expedition/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: The Found Expedition
    Comment: 'Pitfall: The Lost Expedition from your own Xbox disc, as a native program'
    Exec: the-found-expedition
    Icon: the-found-expedition
    Terminal: false
    Categories: Game
    StartupWMClass: io.github.fthomys.the_found_expedition
    X-AppImage-Version: v1.2.0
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
  ID: io.github.fthomys.the_found_expedition
  Name:
    C: The Found Expedition
  Summary:
    C: 'Pitfall: The Lost Expedition from your own Xbox disc, as a native program'
  Description:
    C: >-
      <p>The Found Expedition translates the Xbox version of Pitfall: The Lost Expedition into a program for your
            computer and plays it, on wide screens, at higher resolutions and frame rates, with keyboard and mouse or newer
      controllers.</p>
      <p>The game is not included. You need the image of your own disc, the German, the French, the European or
            the US version. The launcher prepares it once, which takes some minutes.</p>
      <p>This is not the original game but an independent project, not affiliated with or endorsed by Activision, Edge of
            Reality or Microsoft.</p>
  ProjectLicense: GPL-3.0-or-later
  Categories:
  - Game
  Url:
    homepage: https://github.com/fthomys/the-found-expedition
    bugtracker: https://github.com/fthomys/the-found-expedition/issues
  Launchable:
    desktop-id:
    - io.github.fthomys.the_found_expedition.desktop
---
