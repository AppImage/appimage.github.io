---
layout: app

permalink: /Sylas/
description: "The Company OS for humans and AI"
license: "LicenseRef-proprietaryLicenseRef-proprietary"

icons:
  - Sylas/icons/128x128/sylas.png

screenshots:
  - Sylas/screenshot.png

authors:

links:

desktop:
  Desktop Entry:
    Categories: Office
    Comment: The AI-native collaboration platform for modern teams
    Exec: sylas
    StartupWMClass: sylas
    Icon: sylas
    Name: Sylas
    Terminal: false
    Type: Application
    MimeType: x-scheme-handler/sylas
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
  ID: com.sylas.desktop
  Name:
    C: Sylas
  Summary:
    C: The Company OS for humans and AI
  Description:
    C: >-
      <p>Sylas brings your team, company knowledge, and AI together in one workspace built on regular files and open formats
      you own and control.</p>
  ProjectLicense: LicenseRef-proprietary
  Url:
    homepage: https://getsylas.com
  Launchable:
    desktop-id:
    - Sylas.desktop
---
