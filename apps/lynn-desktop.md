---
layout: app

permalink: /lynn-desktop/
description: "Animated AI desktop companion"
license: "MIT"

icons:
  - lynn-desktop/icons/128x128/lynn-desktop.png
screenshots:
- https://lynn.rejaka.id/media/previews/lynn-desktop-v0.2.1.png

authors:
  - name: "REZ3X"
    url: "https://github.com/REZ3X"

links:
  - type: GitHub
    url: REZ3X/lynn-desktop
  - type: Download
    url: https://github.com/REZ3X/lynn-desktop/releases

desktop:
  Desktop Entry:
    Categories: Utility
    Comment: Animated AI desktop companion
    Exec: lynn-desktop
    StartupWMClass: lynn-desktop
    Icon: lynn-desktop
    Name: Lynn
    Terminal: false
    Type: Application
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
  ID: app.lynn.desktop
  Name:
    C: Lynn
  Summary:
    C: Animated AI desktop companion
  Description:
    C: >-
      <p>Lynn is an open-source desktop companion who wanders, reacts, chats, and helps complete tasks across approved applications
      and browser tabs. She can plan steps, use desktop and browser tools, and report their observed results.</p>
  
      <p>Her avatar preview and local chat history are available offline. AI chat and first-time sign-in require an internet
      connection.</p>
  DeveloperName:
    C: REZ3X
  ProjectLicense: MIT
  Categories:
  - Utility
  Url:
    homepage: https://lynn.rejaka.id/
    bugtracker: https://github.com/REZ3X/lynn-desktop/issues
  Launchable:
    desktop-id:
    - Lynn.desktop
  Screenshots:
  - default: true
    caption:
      C: Lynn on a Linux desktop with her task interface and an approved application demonstration
    thumbnails: []
    source-image:
      url: https://lynn.rejaka.id/media/previews/lynn-desktop-v0.2.1.png
      lang: C
  Releases:
  - version: 0.2.1
    unix-timestamp: 1797984000
  - version: 0.2.0
    unix-timestamp: 1797897600
  ContentRating:
    oars-1.1: {}
---
