---
layout: app

permalink: /Odyssey_Launcher/
description: "Browse and launch your games in 3D"
license: "MIT"

icons:
  - Odyssey_Launcher/icons/256x256/odyssey-launcher.png
screenshots:
- https://raw.githubusercontent.com/GeekRhapsody/OdysseyLauncher/main/docs/readme/systems-slab.jpg

authors:
  - name: "GeekRhapsody"
    url: "https://github.com/GeekRhapsody"

links:
  - type: GitHub
    url: GeekRhapsody/OdysseyLauncher
  - type: Download
    url: https://github.com/GeekRhapsody/OdysseyLauncher/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Odyssey Launcher
    Comment: A 3D game launcher
    Exec: OdysseyLauncher
    Icon: odyssey-launcher
    Categories: Game
    Keywords: emulator
    Terminal: false
    StartupWMClass: Odyssey Launcher
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|GeekRhapsody|OdysseyLauncher|latest|OdysseyLauncher-*-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: io.github.geekrhapsody.OdysseyLauncher
  Name:
    C: Odyssey Launcher
  Summary:
    C: Browse and launch your games in 3D
  Description:
    C: >-
      <p>Odyssey Launcher is a fully 3D launcher for your emulators and PC games. Every system and every game is a
            floating 3D model: systems appear as their own consoles, as slabs with their logos or as flat logo cards, and
            games come in their boxes, cases and cabinets, wrapped in their cover art. Pick a system, pick a game, and it
            starts in your emulator. When you quit the game, you&apos;re back where you left off.</p>
      <ul>
        <li>Finds your games in ES-DE&apos;s ROM folders, and your emulators where they&apos;re installed: a distribution&apos;s
      package, a Flatpak or an AppImage</li>
        <li>Downloads covers, screenshots, logos, videos and manuals from ScreenScraper, LaunchBox&apos;s Games DB, IGDB and
      SteamGridDB</li>
        <li>Plays a game&apos;s video and opens its manual</li>
        <li>Gives everyone who plays a profile, with their own saves and play time</li>
        <li>Connects to your RomM server: downloads its games, and syncs saves and savestates between your computers</li>
        <li>Runs Steam games and your own desktop shortcuts and scripts</li>
        <li>Can be driven entirely with a controller, including its settings</li>
        <li>Themes to choose from and download, and your own 3D models for systems and games</li>
      </ul>
  
      <p>Odyssey Launcher includes no games, BIOS files or emulators.</p>
  ProjectLicense: MIT
  Categories:
  - Game
  Keywords:
    C:
    - emulator
    - frontend
    - launcher
    - retro
  Url:
    homepage: https://github.com/GeekRhapsody/OdysseyLauncher
    bugtracker: https://github.com/GeekRhapsody/OdysseyLauncher/issues
  Launchable:
    desktop-id:
    - io.github.geekrhapsody.OdysseyLauncher.desktop
  Screenshots:
  - default: true
    caption:
      C: The systems screen in the Slab theme
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/GeekRhapsody/OdysseyLauncher/main/docs/readme/systems-slab.jpg
      lang: C
  - caption:
      C: Mega Drive games in their cases
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/GeekRhapsody/OdysseyLauncher/main/docs/readme/games-megadrive.jpg
      lang: C
  - caption:
      C: The systems screen in the Console theme
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/GeekRhapsody/OdysseyLauncher/main/docs/readme/systems-console.jpg
      lang: C
  - caption:
      C: Arcade games as cabinets
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/GeekRhapsody/OdysseyLauncher/main/docs/readme/games-arcade.jpg
      lang: C
  - caption:
      C: A game's details, with its description and play history
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/GeekRhapsody/OdysseyLauncher/main/docs/readme/game-details.jpg
      lang: C
  - caption:
      C: The Classic View theme, with flat logo cards over a wallpaper
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/GeekRhapsody/OdysseyLauncher/main/docs/readme/systems-classic-view.jpg
      lang: C
  ContentRating:
    oars-1.1:
      social-info: mild
---
