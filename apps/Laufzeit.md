---
layout: app

permalink: /Laufzeit/
description: "Run Windows games with Wine and Proton"
license: "GPL-3.0-only"

icons:
  - Laufzeit/icons/256x256/laufzeit.png
screenshots:
- https://raw.githubusercontent.com/firsttris/laufzeit/main/docs/screenshot-library.png

authors:
  - name: "firsttris"
    url: "https://github.com/firsttris"

links:
  - type: GitHub
    url: firsttris/laufzeit
  - type: Download
    url: https://github.com/firsttris/laufzeit/releases

desktop:
  Desktop Entry:
    Categories: Game
    Comment: A native Linux app for managing Wine and Proton prefixes to run Windows
      games
    Exec: laufzeit
    StartupWMClass: laufzeit
    Icon: laufzeit
    Name: laufzeit
    Terminal: false
    Type: Application
    X-AppImage-Name: laufzeit
    X-AppImage-Version: UNKNOWN
    X-AppImage-Arch: x86_64
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|firsttris|laufzeit|latest|*x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: io.github.firsttris.Laufzeit
  Name:
    C: Laufzeit
  Summary:
    C: Run Windows games with Wine and Proton
  Description:
    C: >-
      <p>Laufzeit manages Wine and Proton prefixes for Windows games on Linux: add a game, pick a
            runner, and start it. It downloads Proton-GE, Wine and umu-launcher itself, applies the
            game&apos;s protonfixes, and sets up DXVK, MangoHud, Gamescope and GameMode per game.</p>
      <ul>
        <li>A library with artwork from SteamGridDB, categories and play time</li>
        <li>Games from Epic Games, GOG and Amazon Games</li>
        <li>Shortcuts for the desktop, the start menu and Steam</li>
        <li>A command line for scripts and AI agents</li>
      </ul>
  ProjectLicense: GPL-3.0-only
  Categories:
  - Game
  Keywords:
    C:
    - Wine
    - Proton
    - Proton-GE
    - umu
    - Windows games
    - game launcher
    - Epic Games
    - GOG
    - Amazon Games
    - Steam
    - DXVK
    - MangoHud
    - Gamescope
    - Lutris
    - Heroic
    - Bottles
  Url:
    homepage: https://github.com/firsttris/laufzeit
    bugtracker: https://github.com/firsttris/laufzeit/issues
  Launchable:
    desktop-id:
    - laufzeit.desktop
  Screenshots:
  - default: true
    caption:
      C: The library with covers, categories and compatibility badges
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/laufzeit/main/docs/screenshot-library.png
      lang: C
  - caption:
      C: 'A game''s details: play time, runner, prefix and test result'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/laufzeit/main/docs/screenshot-game.png
      lang: C
  - caption:
      C: The installed Proton and Wine runners
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/laufzeit/main/docs/screenshot-runners.png
      lang: C
  - caption:
      C: Downloading a new Proton-GE release
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/laufzeit/main/docs/screenshot-runner-downloads.png
      lang: C
  - caption:
      C: Store games downloading from Epic Games and GOG
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/laufzeit/main/docs/screenshot-downloads.png
      lang: C
  - caption:
      C: The MangoHud overlay settings with a live preview
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/laufzeit/main/docs/screenshot-settings.png
      lang: C
  Releases:
  - version: 0.2.8
    unix-timestamp: 1797552000
  ContentRating:
    oars-1.1: {}
---
