---
layout: app

permalink: /FrameWork/
description: "Customize the Steam Frame from your PC"
license: "GPL-3.0-or-later"

icons:
  - FrameWork/icons/scalable/framework.svg
screenshots:
- https://raw.githubusercontent.com/ZoliSoft/FrameWork/main/docs/images/dashboard.png

authors:
  - name: "ZoliSoft"
    url: "https://github.com/ZoliSoft"

links:
  - type: GitHub
    url: ZoliSoft/FrameWork
  - type: Download
    url: https://github.com/ZoliSoft/FrameWork/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: FrameWork PC Installer
    Comment: Install the Steam Frame companion
    Exec: AppRun
    Icon: framework
    Terminal: true
    Categories: Utility
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|ZoliSoft|FrameWork|latest|FrameWork-PC.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: org.framework.PCCompanion
  Name:
    C: FrameWork
  Summary:
    C: Customize the Steam Frame from your PC
  Description:
    C: >-
      <p>FrameWork customizes the Steam Frame: a Panel launcher, a Command Bar, wrist Bracers, a Visor HUD and your PC monitors
      in VR.</p>
  
      <p>This AppImage installs the FrameWork PC App and its Monitors helper in your home folder.</p>
  ProjectLicense: GPL-3.0-or-later
  Url:
    homepage: https://github.com/ZoliSoft/FrameWork
    bugtracker: https://github.com/ZoliSoft/FrameWork/issues
    help: https://github.com/ZoliSoft/FrameWork/blob/main/docs/User_Guide.md
    donation: https://ko-fi.com/zolisoft
  Launchable:
    desktop-id:
    - org.framework.PCCompanion.desktop
  Screenshots:
  - default: true
    caption:
      C: The PC App's Dashboard, connected to a Steam Frame
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/ZoliSoft/FrameWork/main/docs/images/dashboard.png
      lang: C
  ContentRating:
    oars-1.1: {}
---
