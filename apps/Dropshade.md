---
layout: app

permalink: /Dropshade/
description: "A drop-down terminal that slides over your windows"
license: "MIT"

icons:
  - Dropshade/icons/scalable/dev.samuelba.Dropshade.svg

screenshots:
  - Dropshade/screenshot.png

authors:
  - name: "samuelba"
    url: "https://github.com/samuelba"

links:
  - type: GitHub
    url: samuelba/dropshade
  - type: Download
    url: https://github.com/samuelba/dropshade/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Dropshade
    GenericName: Terminal
    Comment: A drop-down terminal that slides over your windows
    Exec: dropshade
    Icon: dev.samuelba.Dropshade
    Terminal: false
    Categories: System
    Keywords: terminal
    StartupNotify: true
    StartupWMClass: dev.samuelba.Dropshade
    SingleMainWindow: true
    Actions: new-tab
    X-AppImage-Version: 0.17.3
  Desktop Action new-tab:
    Name: New Tab
    Exec: dropshade new-tab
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
  ID: dev.samuelba.Dropshade
  Name:
    C: Dropshade
  Summary:
    C: A drop-down terminal that slides over your windows
  Description:
    C: >-
      <p>Press a key and Dropshade slides down from the top of the screen; press it again and it is
            gone. It runs natively on Wayland, with a small GNOME Shell extension that places it, keeps it
            above other windows and animates it.</p>
      <ul>
        <li>Tabs that can be renamed, reordered and placed on any side of the window</li>
        <li>Tabs and their directories come back after a restart; save sets of tabs as layouts</li>
        <li>Themes, fonts, transparency and keybindings in one live-reloading config file</li>
        <li>Kitty keyboard protocol, so Shift+Enter works in tools like Claude Code</li>
        <li>Mouse reporting, hyperlinks, input methods and bracketed paste</li>
      </ul>
  ProjectLicense: MIT
  Categories:
  - System
  - TerminalEmulator
  Url:
    homepage: https://github.com/samuelba/dropshade
    bugtracker: https://github.com/samuelba/dropshade/issues
  Launchable:
    desktop-id:
    - dev.samuelba.Dropshade.desktop
  Provides:
    binaries:
    - dropshade
  Releases:
  - version: 0.1.0
    unix-timestamp: 1794268800
  ContentRating:
    oars-1.1: {}
---
