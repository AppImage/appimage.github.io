---
layout: app

permalink: /SWHub/
description: "Study, review, and play Go"
license: "LicenseRef-SWHub-Proprietary"

icons:
  - SWHub/icons/512x512/wqhub.png

screenshots:
  - SWHub/screenshot.png

authors:
  - name: "SoumyaK4"
    url: "https://github.com/SoumyaK4"

links:
  - type: GitHub
    url: SoumyaK4/SWHub
  - type: Download
    url: https://github.com/SoumyaK4/SWHub/releases

desktop:
  Desktop Entry:
    Version: 1.0
    Type: Application
    Terminal: false
    Name: SWHub
    Exec: swhub %f
    Icon: wqhub
    StartupNotify: true
    StartupWMClass: com.soumyak4.swhub
    Categories: Game
    MimeType: application/x-go-sgf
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
  ID: com.soumyak4.swhub
  Name:
    C: SWHub
  Summary:
    C: Study, review, and play Go
  Description:
    C: >-
      <p>SWHub is a desktop Go application with study boards, game records,
            training tools, KataGo analysis, online play, and optional FoxWQ and
            Teaching Rooms builds.</p>
  ProjectLicense: LicenseRef-SWHub-Proprietary
  Url:
    homepage: https://github.com/SoumyaK4/SWHub
  Launchable:
    desktop-id:
    - com.soumyak4.swhub.desktop
  Provides:
    binaries:
    - swhub
  ContentRating:
    oars-1.1: {}
---
