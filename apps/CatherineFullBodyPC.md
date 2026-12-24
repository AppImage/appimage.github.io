---
layout: app

permalink: /CatherineFullBodyPC/
description: "Unofficial PC port of Catherine: Full Body, bring your own game package"
license: "GPL-2.0-or-later"

icons:
  - CatherineFullBodyPC/icons/256x256/catherine-full-body-pc.png

screenshots:
  - CatherineFullBodyPC/screenshot.png

authors:
  - name: "saulob"
    url: "https://github.com/saulob"

links:
  - type: GitHub
    url: saulob/catherine-full-body-pc
  - type: Download
    url: https://github.com/saulob/catherine-full-body-pc/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: 'Catherine: Full Body PC'
    Comment: 'Unofficial PC port of Catherine: Full Body, bring your own game package'
    Exec: AppRun
    Icon: catherine-full-body-pc
    Categories: Game
    Keywords: Catherine
    Terminal: false
    Actions: Launcher
  Desktop Action Launcher:
    Name: Show launcher
    Exec: AppRun --launcher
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
    X-AppImage-Glibc-Required: GLIBC_2.30
    X-AppImage-Payload-License: GPL-2.0

appdata:
  Type: desktop-application
  ID: io.github.saulob.catherine_full_body_pc
  Name:
    C: 'Catherine: Full Body PC'
  Summary:
    C: 'Unofficial PC port of Catherine: Full Body, bring your own game package'
  Description:
    C: >-
      <p>An unofficial native PC port of the PS4 release of Catherine: Full Body. The game&apos;s own x86-64 code runs directly
            on the PC through replacement PS4 system libraries and a Vulkan renderer derived from shadPS4.</p>
      <p>No game files are included. Install your own decrypted package or extracted game folder from the launcher:
            CUSA14836 1.00 (USA) or CUSA15036 1.00 and 1.01 (Europe).</p>
      <ul>
        <li>Render resolution options, Skip Intro and Remove Cutscene Borders</li>
        <li>Frame rate options from 30 to 240 FPS with the game itself running at its original speed</li>
        <li>Nintendo Controls, controller assignment by player and a keyboard player</li>
        <li>Online play, Brazilian Portuguese translation, local trophies, Bug Report and a built-in updater</li>
      </ul>
  
      <p>Catherine: Full Body is a trademark of ATLUS / SEGA. This port is not affiliated with or endorsed by them.</p>
  ProjectLicense: GPL-2.0-or-later
  Categories:
  - Game
  - LogicGame
  Url:
    homepage: https://github.com/saulob/catherine-full-body-pc
    bugtracker: https://github.com/saulob/catherine-full-body-pc/issues
  Icon:
    stock: catherine-full-body-pc
  Launchable:
    desktop-id:
    - io.github.saulob.catherine_full_body_pc.desktop
  Releases:
  - version: 0.2.0
    unix-timestamp: 1798070400
---
