---
layout: app

permalink: /Pokopia_Editor/
description: "Edit Pokopia saves and install game mods"
license: "GPL-3.0-only"

icons:
  - Pokopia_Editor/icons/512x512/pokopia-editor.png

screenshots:
  - Pokopia_Editor/screenshot.png

authors:
  - name: "cycalo"
    url: "https://github.com/cycalo"

links:
  - type: GitHub
    url: cycalo/Pokopia-Editor
  - type: Download
    url: https://github.com/cycalo/Pokopia-Editor/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Pokopia Editor
    Comment: Edit Pokopia saves and manage mods
    Exec: PokopiaEditor %f
    Icon: pokopia-editor
    Terminal: false
    Categories: Game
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
  ID: pokopia-editor
  Name:
    C: Pokopia Editor
  Summary:
    C: Edit Pokopia saves and install game mods
  Description:
    C: >-
      <p>A save editor for Pokopia: bag, residents, moves and emotes, wardrobe, collection, and your islands in 2D and 3D.
            It also installs game mods such as Play as Pokemon into a Switch emulator. A fan-made tool, not affiliated with
            Nintendo, Game Freak or The Pokémon Company.</p>
  ProjectLicense: GPL-3.0-only
  Categories:
  - Game
  Url:
    homepage: https://github.com/cycalo/Pokopia-Editor
    bugtracker: https://github.com/cycalo/Pokopia-Editor/issues
  Launchable:
    desktop-id:
    - pokopia-editor.desktop
  ContentRating:
    oars-1.1: {}
---
