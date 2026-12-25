---
layout: app

permalink: /Zelda_3D_Revamped/
description: "Play Ocarina of Time 3D and Majora's Mask 3D on a PC"
license: "MIT AND GPL-2.0-or-later"

icons:
  - Zelda_3D_Revamped/icons/scalable/zelda3d-revamped.svg

screenshots:
  - Zelda_3D_Revamped/screenshot.png

authors:
  - name: "SomeoneIsWorking"
    url: "https://github.com/SomeoneIsWorking"

links:
  - type: GitHub
    url: SomeoneIsWorking/zelda3d-revamped
  - type: Download
    url: https://github.com/SomeoneIsWorking/zelda3d-revamped/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: 'Zelda3D: Revamped'
    Comment: Ocarina of Time 3D and Majora's Mask 3D with their mods
    Exec: zelda3d-revamped
    Icon: zelda3d-revamped
    Terminal: false
    Categories: Game
    X-PaintedWall-BoxArt: 3ds/Legend of Zelda, The - Ocarina of Time 3D (USA) (En,Fr,Es)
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
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: io.github.someoneisworking.zelda3d_revamped
  Name:
    C: 'Zelda3D: Revamped'
  Summary:
    C: Play Ocarina of Time 3D and Majora's Mask 3D on a PC
  Description:
    C: >-
      <p>Plays The Legend of Zelda: Ocarina of Time 3D and Majora&apos;s Mask 3D as PC games: one window, one screen, a
            gamepad or keyboard and mouse, at 60 fps. The games are not included: the first start asks for the folder that
            holds the player&apos;s own dumps, and sets everything else up.</p>
  ProjectLicense: MIT AND GPL-2.0-or-later
  Categories:
  - Game
  Url:
    homepage: https://github.com/SomeoneIsWorking/zelda3d-revamped
    bugtracker: https://github.com/SomeoneIsWorking/zelda3d-revamped/issues
  Launchable:
    desktop-id:
    - zelda3d-revamped.desktop
  Provides:
    binaries:
    - zelda3d-revamped
  ContentRating:
    oars-1.1: {}
---
