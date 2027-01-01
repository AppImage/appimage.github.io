---
layout: app

permalink: /gStone_WoT_Replay_Player/
description: "Play World of Tanks replays"
license: "GPL-3.0-or-later"

icons:
  - gStone_WoT_Replay_Player/icons/scalable/gstone-wot-replay-player.svg

screenshots:
  - gStone_WoT_Replay_Player/screenshot.png

authors:
  - name: "gstone-apps"
    url: "https://github.com/gstone-apps"

links:
  - type: GitHub
    url: gstone-apps/gstone-wot-replay-player
  - type: Download
    url: https://github.com/gstone-apps/gstone-wot-replay-player/releases

desktop:
  Desktop Entry:
    Version: 1.0
    Type: Application
    Name: gStone WoT Replay Player
    Comment: Play World of Tanks replays
    Exec: gstone-wot-replay-player
    Icon: gstone-wot-replay-player
    Terminal: false
    Categories: Game
    StartupNotify: true
    StartupWMClass: gstone-wot-replay-player
    X-AppImage-Version: 1.9.3
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|gstone-apps|gstone-wot-replay-player|latest|gStone-WoT-Replay-Player-*-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: gstone-wot-replay-player
  Name:
    C: gStone WoT Replay Player
  Summary:
    C: Play World of Tanks replays
  Description:
    C: >-
      <p>Lists World of Tanks replays and plays one on Linux.</p>
  ProjectLicense: GPL-3.0-or-later
  Launchable:
    desktop-id:
    - gstone-wot-replay-player.desktop
  Releases:
  - version: 1.9.3
    unix-timestamp: 1798761600
  - version: 1.9.2
    unix-timestamp: 1798761600
  - version: 1.9.1
    unix-timestamp: 1796256000
  - version: '1.9'
    unix-timestamp: 1795910400
  - version: '1.8'
    unix-timestamp: 1795824000
  - version: '1.7'
    unix-timestamp: 1795824000
  - version: '1.6'
    unix-timestamp: 1795824000
  - version: '1.5'
    unix-timestamp: 1795824000
  - version: '1.4'
    unix-timestamp: 1795824000
  - version: '1.3'
    unix-timestamp: 1795824000
  - version: '0.2'
    unix-timestamp: 1795824000
  - version: '0.1'
    unix-timestamp: 1795824000
---
