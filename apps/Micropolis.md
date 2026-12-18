---
layout: app

permalink: /Micropolis/
description: "Open source city simulation"
license: "GPL-3.0-only"

icons:
  - Micropolis/icons/256x256/io.github.dheid.micropolis.png
screenshots:
- https://raw.githubusercontent.com/dheid/micropolis/main/packaging/screenshots/city.png

authors:
  - name: "dheid"
    url: "https://github.com/dheid"

links:
  - type: GitHub
    url: dheid/micropolis
  - type: Download
    url: https://github.com/dheid/micropolis/releases

desktop:
  Desktop Entry:
    Name: Micropolis
    Comment: Micropolis - open source city simulation based on the classic city-building
      game
    Exec: Micropolis
    Icon: io.github.dheid.micropolis
    Terminal: false
    Type: Application
    Categories: Game
    StartupWMClass: micropolisj-Micropolis
    X-AppImage-Version: 2.7.0
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|dheid|micropolis|latest|Micropolis-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.17
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: io.github.dheid.micropolis
  Name:
    C: Micropolis
  Summary:
    C: Open source city simulation
  Description:
    C: >-
      <p>Zone land, lay roads and power lines, balance the budget and keep your
  
      citizens content while your town grows into a metropolis. Fire, flood,
  
      earthquake, tornado and a very large lizard are all part of the job.</p>
  
      <p>Micropolis is free software, continuing the Java version of the GPL release
  
      of the classic city-building game. It includes its own Java runtime.</p>
  ProjectLicense: GPL-3.0-only
  Categories:
  - Game
  - Simulation
  Url:
    homepage: https://github.com/dheid/micropolis
    bugtracker: https://github.com/dheid/micropolis/issues
  Icon:
    stock: io.github.dheid.micropolis
  Launchable:
    desktop-id:
    - io.github.dheid.micropolis.desktop
  Screenshots:
  - default: true
    caption:
      C: A grown city in the classic mode
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/dheid/micropolis/main/packaging/screenshots/city.png
      width: 1280
      height: 720
      lang: C
  - caption:
      C: Traffic density on the overview map
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/dheid/micropolis/main/packaging/screenshots/overlay.png
      width: 1280
      height: 720
      lang: C
  - caption:
      C: Taxes and funding in the budget
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/dheid/micropolis/main/packaging/screenshots/budget.png
      width: 1280
      height: 720
      lang: C
  Releases:
  - version: 2.7.0
    unix-timestamp: 1797379200
  ContentRating:
    oars-1.1:
      violence-fantasy: mild
---
