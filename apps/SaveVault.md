---
layout: app

permalink: /SaveVault/
description: "Back up, restore and sync game saves"
license: "MIT"

icons:
  - SaveVault/icons/scalable/savevault.svg

screenshots:
  - SaveVault/screenshot.png

authors:
  - name: "jimvekemans"
    url: "https://github.com/jimvekemans"

links:
  - type: GitHub
    url: jimvekemans/SaveVault
  - type: Download
    url: https://github.com/jimvekemans/SaveVault/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.0
    Name: SaveVault
    GenericName: Game Save Manager
    Comment: Automatic game save backup, profiles, rollback and sync
    Exec: save_game_manager
    Icon: savevault
    Terminal: false
    Categories: Utility
    Keywords: game
    StartupWMClass: savevault
    X-AppImage-Version: 1.0.1
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|jimvekemans|SaveVault|latest|SaveVault-*-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: io.github.jimvekemans.SaveVault
  Name:
    C: SaveVault
  Summary:
    C: Back up, restore and sync game saves
  Description:
    C: >-
      <p>SaveVault finds your installed games and their save folders, snapshots every change, and lets you go back to any earlier
      point.</p>
  
      <ul>
        <li>Finds games from Steam, GOG, Epic, Heroic, Lutris, Bottles, RetroArch and more</li>
        <li>Keeps separate save profiles per game and records mod setups</li>
        <li>Syncs saves between PCs through a private git repository</li>
      </ul>
  DeveloperName:
    C: Jim Vekemans
  ProjectLicense: MIT
  Url:
    homepage: https://github.com/jimvekemans/SaveVault
    bugtracker: https://github.com/jimvekemans/SaveVault/issues
  Launchable:
    desktop-id:
    - savevault.desktop
  Provides:
    binaries:
    - save_game_manager
  Releases:
  - version: 1.0.1
    unix-timestamp: 1797552000
  ContentRating:
    oars-1.1: {}
---
