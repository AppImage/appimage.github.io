---
layout: app

permalink: /AC1Recomp/
description: "Set up and play the original Armored Core trilogy on PC"

icons:
  - AC1Recomp/icons/256x256/AC1Recomp.png

screenshots:
  - AC1Recomp/screenshot.png

authors:
  - name: "NeonLightning"
    url: "https://github.com/NeonLightning"

links:
  - type: GitHub
    url: NeonLightning/AC1Recomp
  - type: Download
    url: https://github.com/NeonLightning/AC1Recomp/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: AC1Recomp
    Exec: AppRun
    Icon: AC1Recomp
    Categories: Game
    Terminal: false
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|NeonLightning|AC1Recomp|latest|AC1Recomp-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true

appdata:
  Type: desktop-application
  ID: io.github.neonlightning.ac1recomp
  Name:
    C: AC1Recomp
  Summary:
    C: Set up and play the original Armored Core trilogy on PC
  Description:
    C: >-
      <p>Choose your own US PlayStation disc images for Armored Core, Project Phantasma
          or Master of Arena. The launcher builds each game locally with the included
          offline tools. Game discs are required and are supplied by the player.</p>
      <p>Configure controllers, choose OpenGL or Vulkan and manage shared memory
          cards. Armored Core also supports two-player Link VS over a network.</p>
  Categories:
  - Game
  - ActionGame
  Url:
    homepage: https://github.com/NeonLightning/AC1Recomp
    bugtracker: https://github.com/NeonLightning/AC1Recomp/issues
    help: https://github.com/NeonLightning/AC1Recomp#readme
  Launchable:
    desktop-id:
    - io.github.neonlightning.ac1recomp.desktop
  Releases:
  - version: 0.2.18
    unix-timestamp: 1797724800
---
