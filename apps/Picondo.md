---
layout: app

permalink: /Picondo/
description: "Modern Ham Radio Logging Application"
license: "LicenseRef-proprietary"

icons:
  - Picondo/icons/128x128/uk.co.connectina.Picondo.png
screenshots:
- https://www.connectina.co.uk/picondo/screenshots/main-window.png

authors:

links:
  - type: Download
    url: https://www.connectina.co.uk/picondo/downloads/Picondo-latest-x86_64.AppImage

desktop:
  Desktop Entry:
    Type: Application
    Name: Picondo
    X-AppImage-Version: 1.0.13
    GenericName: Ham Radio Logging
    Comment: Modern Ham Radio Logging Application
    Exec: picondo
    Icon: uk.co.connectina.Picondo
    Categories: Utility
    Terminal: false
    Keywords: ham
    StartupWMClass: uk.co.connectina.picondo.App
  AppImageHub:
    X-AppImage-UpdateInformation: zsync|https://www.connectina.co.uk/picondo/downloads/Picondo-latest-x86_64.AppImage.zsync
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

appdata:
  Type: desktop-application
  ID: uk.co.connectina.Picondo
  Name:
    C: Picondo
  Summary:
    C: Modern Ham Radio Logging Application
  Description:
    C: >-
      <p>Picondo is a modern ham radio logging application designed for amateur radio operators.
                  It supports contest logging, POTA/SOTA activations, DX operations, and digital modes like FT8.</p>
      <p>Features:</p>
  
      <ul>
        <li>Comprehensive QSO logging with SQLite database</li>
        <li>Contest support with Cabrillo export</li>
        <li>POTA and SOTA activation tracking</li>
        <li>DX cluster integration</li>
        <li>Digital mode support (FT8, WSJT-X integration)</li>
        <li>Radio control via hamlib (CAT interface)</li>
        <li>Modern JavaFX user interface</li>
      </ul>
  ProjectLicense: LicenseRef-proprietary
  Categories:
  - Network
  - Utility
  Keywords:
    C:
    - ham radio
    - amateur radio
    - logging
    - QSO
    - contest
    - POTA
    - SOTA
    - FT8
  Url:
    homepage: https://www.connectina.co.uk/picondo
  Launchable:
    desktop-id:
    - uk.co.connectina.Picondo.desktop
  Provides:
    binaries:
    - picondo
  Screenshots:
  - default: true
    caption:
      C: Picondo main QSO logging window
    thumbnails: []
    source-image:
      url: https://www.connectina.co.uk/picondo/screenshots/main-window.png
      lang: C
  - caption:
      C: Live DX Cluster activity
    thumbnails: []
    source-image:
      url: https://www.connectina.co.uk/picondo/screenshots/dx-spots.png
      lang: C
  - caption:
      C: Contest information and setup
    thumbnails: []
    source-image:
      url: https://www.connectina.co.uk/picondo/screenshots/contest-info.png
      lang: C
  - caption:
      C: QSL card settings
    thumbnails: []
    source-image:
      url: https://www.connectina.co.uk/picondo/screenshots/qsl-card.png
      lang: C
  Releases:
  - version: 1.0.13
    unix-timestamp: 1795824000
    description:
      C: >-
        <p>Updates release</p>
  ContentRating:
    oars-1.1: {}
---
