---
layout: app

permalink: /WRC_4/
description: "Prepare and play WRC 4 from your own PS2 disc image"
license: "MIT"

icons:
  - WRC_4/icons/512x512/wrc-4.png

screenshots:
  - WRC_4/screenshot.png

authors:
  - name: "PipeKnight"
    url: "https://github.com/PipeKnight"

links:
  - type: GitHub
    url: PipeKnight/wrc-4
  - type: Download
    url: https://github.com/PipeKnight/wrc-4/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: WRC 4 Recomp
    Exec: AppRun
    Icon: wrc-4
    Categories: Game
    Terminal: true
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
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: io.github.PipeKnight.WRC4
  Name:
    C: WRC 4 Recomp
  Summary:
    C: Prepare and play WRC 4 from your own PS2 disc image
  Description:
    C: >-
      <p>This independent port compiles the game on your computer and reads its data from your disc image.
          No game data is included.</p>
  ProjectLicense: MIT
  Categories:
  - Game
  - SportsGame
  Url:
    homepage: https://github.com/PipeKnight/wrc-4
  Launchable:
    desktop-id:
    - io.github.PipeKnight.WRC4.desktop
  Releases:
  - version: 1.0.2
    unix-timestamp: 1798502400
  ContentRating:
    oars-1.1: {}
---
