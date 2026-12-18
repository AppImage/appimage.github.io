---
layout: app

permalink: /Termigator/
description: "SSH launcher and terminal with saved connections"
license: "MIT"

icons:
  - Termigator/icons/256x256/termigator.png
screenshots:
- https://raw.githubusercontent.com/Ernold11/Termigator/main/assets/screenshots/hosts.png

authors:
  - name: "Ernold11"
    url: "https://github.com/Ernold11"

links:
  - type: GitHub
    url: Ernold11/Termigator
  - type: Download
    url: https://github.com/Ernold11/Termigator/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.0
    Name: Termigator
    GenericName: SSH launcher
    Comment: SSH bookmarks and favorite commands — embedded terminal (QTermWidget) or
      external Konsole
    Keywords: ssh
    Exec: termigator
    Icon: termigator
    Terminal: false
    StartupNotify: true
    StartupWMClass: termigator
    Categories: Network
    Actions: toggle
    X-AppImage-Version: 0.11.2
  Desktop Action toggle:
    Name: Show / hide Termigator
    Exec: termigator --toggle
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
  ID: io.github.ernold11.termigator
  Name:
    C: Termigator
  Summary:
    C: SSH launcher and terminal with saved connections
  Description:
    C: >-
      <p>A lightweight SSH launcher and terminal for your desktop: saved connections in a folder tree,
            an embedded terminal built on Ghostty&apos;s terminal engine or an external Konsole window,
            a file sidebar, tunnels, and RDP, VNC, telnet and serial launching.</p>
      <ul>
        <li>Connections in nested folders with drag and drop, search and quick connect</li>
        <li>Embedded terminal with tabs, split panes, detachable tabs, session logging and MultiExec</li>
        <li>Files panel that follows the active SSH tab and reuses its connection</li>
        <li>SSH tunnels, an encrypted password vault and import from PuTTY, MobaXterm, Remmina and ~/.ssh/config</li>
      </ul>
  ProjectLicense: MIT
  Categories:
  - Network
  Url:
    homepage: https://github.com/Ernold11/Termigator
    bugtracker: https://github.com/Ernold11/Termigator/issues
  Launchable:
    desktop-id:
    - termigator.desktop
  Provides:
    binaries:
    - termigator
  Screenshots:
  - default: true
    caption:
      C: Host tree with labels and a split terminal
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Ernold11/Termigator/main/assets/screenshots/hosts.png
      lang: C
  - caption:
      C: Files panel following a local shell
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Ernold11/Termigator/main/assets/screenshots/files.png
      lang: C
  ContentRating:
    oars-1.1: {}
---
