---
layout: app

permalink: /gStone_Sticky_Notes/
description: "Desktop sticky notes stored on this computer"
license: "GPL-3.0-or-later"

icons:
  - gStone_Sticky_Notes/icons/scalable/gstone.svg

screenshots:
  - gStone_Sticky_Notes/screenshot.png

authors:
  - name: "gstone-apps"
    url: "https://github.com/gstone-apps"

links:
  - type: GitHub
    url: gstone-apps/gstone-sticky-notes
  - type: Download
    url: https://github.com/gstone-apps/gstone-sticky-notes/releases

desktop:
  Desktop Entry:
    Version: 1.0
    Type: Application
    Name: gStone Sticky Notes
    Comment: Desktop notes stored on this computer
    Exec: gstone
    Icon: gstone
    Terminal: false
    Categories: Utility
    StartupNotify: true
    StartupWMClass: gstone
    X-AppImage-Version: 1.35.1
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|gstone-apps|gstone-sticky-notes|latest|gStone-*-x86_64.AppImage.zsync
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
  ID: gstone
  Name:
    C: gStone Sticky Notes
  Summary:
    C: Desktop sticky notes stored on this computer
  Description:
    C: >-
      <p>Desktop sticky notes stored on this computer. Notes stay in one file, with backups kept beside them.</p>
  ProjectLicense: GPL-3.0-or-later
  Launchable:
    desktop-id:
    - gstone.desktop
  Releases:
  - version: 1.35.1
    unix-timestamp: 1798761600
  - version: 1.35.0
    unix-timestamp: 1798675200
  - version: 1.34.8
    unix-timestamp: 1796256000
  - version: 1.34.7
    unix-timestamp: 1795996800
  - version: 1.34.6
    unix-timestamp: 1795996800
  - version: 1.34.5
    unix-timestamp: 1795996800
  - version: 1.34.4
    unix-timestamp: 1795737600
  - version: 1.34.3
    unix-timestamp: 1795392000
  - version: 1.34.2
    unix-timestamp: 1795305600
  - version: 1.34.1
    unix-timestamp: 1795219200
  - version: '1.34'
    unix-timestamp: 1795219200
---
