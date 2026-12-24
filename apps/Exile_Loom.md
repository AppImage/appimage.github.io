---
layout: app

permalink: /Exile_Loom/
description: "Plan, compare, and refine Path of Exile 2 builds offline"
license: "MIT"

icons:
  - Exile_Loom/icons/256x256/io.github.demonmagus.Planner.png

screenshots:
  - Exile_Loom/screenshot.png

authors:
  - name: "Clarke-Projects"
    url: "https://github.com/Clarke-Projects"

links:
  - type: GitHub
    url: Clarke-Projects/exile-loom
  - type: Download
    url: https://github.com/Clarke-Projects/exile-loom/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Exile Loom
    Comment: Plan builds, inspect gear and manage loot filters offline
    Exec: exile-loom
    Icon: io.github.demonmagus.Planner
    Terminal: false
    Categories: Game
    X-AppImage-Libc: bundled
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: io.github.demonmagus.Planner
  Name:
    C: Exile Loom
  Summary:
    C: Plan, compare, and refine Path of Exile 2 builds offline
  Description:
    C: >-
      <p>Exile Loom is an unofficial desktop workbench for Path of Exile 2 planning: builds and equipment, gem links and damage
      components, the passive tree with route comparison, the codex with patch handling, a crafting workbench, and loot-filter
      editing — all local, with sourced data and no account required.</p>
  
      <p>It ships an optional local MCP server so an agent can propose builds and loot-filter changes for owner approval.</p>
  ProjectLicense: MIT
  Url:
    homepage: https://github.com/Clarke-Projects/exile-loom
  Launchable:
    desktop-id:
    - io.github.demonmagus.Planner.desktop
  Releases:
  - version: 0.4.0
    unix-timestamp: 1798070400
  - version: 0.3.1
    unix-timestamp: 1797984000
  - version: 0.3.0
    unix-timestamp: 1797811200
  - version: 0.2.0
    unix-timestamp: 1797811200
  - version: 0.1.0
    unix-timestamp: 1797552000
  ContentRating:
    oars-1.1: {}
---
