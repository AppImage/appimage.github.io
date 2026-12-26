---
layout: app

permalink: /Story_Loom/
description: "Offline screenplay editor with multi-character local AI table reads"
license: "LicenseRef-ProprietaryLicenseRef-Proprietary"

icons:
  - Story_Loom/icons/256x256/story-loom.png

screenshots:
  - Story_Loom/screenshot.png

authors:
  - name: "hannes-wan"
    url: "https://github.com/hannes-wan"

links:
  - type: GitHub
    url: hannes-wan/story-loom-official
  - type: Download
    url: https://github.com/hannes-wan/story-loom-official/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Story Loom
    Comment: Offline screenplay editor with multi-character local AI table reads
    Exec: story-loom %f
    Icon: story-loom
    Terminal: false
    Categories: Office
    StartupWMClass: com.hannessoftware.story-loom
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

appdata:
  Type: desktop-application
  ID: com.hannessoftware.story-loom
  Name:
    C: Story Loom
  Summary:
    C: Offline screenplay editor with multi-character local AI table reads
  Description:
    C: >-
      <p>Write scripts in Fountain or Final Draft XML, assign 12 distinct local voices across characters, run offline multi-character
      table reads with active-line follow, and export searchable Courier Prime PDFs and 24 kHz WAV audio without cloud uploads.</p>
  ProjectLicense: LicenseRef-Proprietary
  Url:
    homepage: https://hannes-software.com/
  Launchable:
    desktop-id:
    - com.hannessoftware.story-loom.desktop
  Releases:
  - version: 0.1.5
    unix-timestamp: 1796083200
  - version: 0.1.4
    unix-timestamp: 1796083200
  - version: 0.1.3
    unix-timestamp: 1795996800
  - version: 0.1.2
    unix-timestamp: 1795996800
  - version: 0.1.1
    unix-timestamp: 1795824000
  - version: 0.1.0
    unix-timestamp: 1795737600
---
