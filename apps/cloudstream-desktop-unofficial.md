---
layout: app

permalink: /cloudstream-desktop-unofficial/
description: "CloudStream desktop streaming application"
license: "GPL-3.0-onlyGPL-3.0-only"

icons:
  - cloudstream-desktop-unofficial/icons/256x256/CloudStream.png

screenshots:
  - cloudstream-desktop-unofficial/screenshot.png

authors:
  - name: "CeeSmag"
    url: "https://github.com/CeeSmag"

links:
  - type: GitHub
    url: CeeSmag/cloudstream-desktop-unofficial
  - type: Download
    url: https://github.com/CeeSmag/cloudstream-desktop-unofficial/releases

desktop:
  Desktop Entry:
    Name: CloudStream
    Comment: CloudStream desktop streaming application
    Exec: cloudstream
    Icon: CloudStream
    Terminal: false
    Type: Application
    Categories: AudioVideo
    StartupWMClass: CloudStream
    X-AppImage-Version: 0.7.3
    X-AppImage-Name: CloudStream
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
  ID: com.cloudstream.desktop
  Name:
    C: CloudStream
  Summary:
    C: CloudStream desktop streaming application
  Description:
    C: >-
      <p>CloudStream is a fast and responsive desktop streaming application with universal extension support.</p>
  ProjectLicense: GPL-3.0-only
  Url:
    homepage: https://github.com/CeeSmag/cloudstream-desktop-unofficial
  Launchable:
    desktop-id:
    - com.cloudstream.desktop.desktop
  Releases:
  - version: 0.7.3
    unix-timestamp: 1798761600
  ContentRating:
    oars-1.1: {}
---
