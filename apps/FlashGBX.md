---
layout: app

permalink: /FlashGBX/
description: "Reads and writes Game Boy and Game Boy Advance cartridges"
license: "GPL-3.0-or-later"

icons:
  - FlashGBX/icons/256x256/flashgbx.png

screenshots:
  - FlashGBX/screenshot.png

authors:
  - name: "Lesserkuma"
    url: "https://github.com/Lesserkuma"

links:
  - type: GitHub
    url: Lesserkuma/FlashGBX
  - type: Download
    url: https://github.com/Lesserkuma/FlashGBX/releases

desktop:
  Desktop Entry:
    Name: FlashGBX
    Exec: FlashGBX
    Icon: flashgbx
    StartupWMClass: flashgbx
    Comment: Interface software for GB/GBC/GBA cart readers
    Type: Application
    Categories: Game
    X-AppImage-Version: 5.2.1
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
  ID: flashgbx
  Name:
    C: FlashGBX
  Summary:
    C: Reads and writes Game Boy and Game Boy Advance cartridges
  Description:
    C: >-
      <p>FlashGBX reads and writes Game Boy, Game Boy Color and Game Boy Advance
          cartridge data using compatible cartridge reader/writer hardware.</p>
      <ul>
        <li>Backup, restore and erase save data, including Real Time Clock registers</li>
        <li>Backup ROM data from game cartridges</li>
        <li>Write new ROMs to a wide variety of flash cartridges</li>
        <li>Automatically detect many reproduction and flash cartridges</li>
        <li>Query flash chips, including Common Flash Interface information</li>
        <li>Decode and extract Game Boy Camera photos from save data</li>
        <li>Generate ROM dump reports for game preservation</li>
      </ul>
  
      <p>Compatible cartridge reader/writer hardware includes GBxCart RW, GBFlash,
          Joey Jr and Game Bub.</p>
  DeveloperName:
    C: Lesserkuma
  ProjectLicense: GPL-3.0-or-later
  Categories:
  - Game
  - Utility
  Url:
    homepage: https://github.com/Lesserkuma/FlashGBX
    bugtracker: https://github.com/Lesserkuma/FlashGBX/issues
  Launchable:
    desktop-id:
    - flashgbx.desktop
  Provides:
    binaries:
    - FlashGBX
  Releases:
  - version: 5.2.1
    unix-timestamp: 1793491200
  ContentRating:
    oars-1.1: {}
---
