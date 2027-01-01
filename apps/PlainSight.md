---
layout: app

permalink: /PlainSight/
description: "Read what a program does in everyday language"
license: "MIT"

icons:
  - PlainSight/icons/1024x1024/plainsight.png

screenshots:
  - PlainSight/screenshot.png

authors:
  - name: "Amishgangsta"
    url: "https://github.com/Amishgangsta"

links:
  - type: GitHub
    url: Amishgangsta/Plain-Sight
  - type: Download
    url: https://github.com/Amishgangsta/Plain-Sight/releases

desktop:
  Desktop Entry:
    Name: PlainSight
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: plainsight
    StartupWMClass: plainsight
    X-AppImage-Version: 1.5.0
    X-AppImage-Homepage: https://github.com/Amishgangsta/Plain-Sight
    X-AppImage-Name: PlainSight
    X-AppImage-Arch: x86_64
    X-AppImage-UpdateURL: https://github.com/Amishgangsta/Plain-Sight
    Comment: Read what a program does in everyday language
    Categories: Development
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Amishgangsta|Plain-Sight|latest|PlainSight-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT

electron: {"name":"plainsight","productName":"PlainSight","version":"1.5.0","description":"Read what a program does in everyday language","author":{"name":"Randy Vickers","email":"173330175+Amishgangsta@users.noreply.github.com"},"homepage":"https://github.com/Amishgangsta/Plain-Sight","license":"MIT","updateKey":"MCowBQYDK2VwAyEAsaHBIHqFYN2LEJZ8iPExfw2NEMCDb/XcnSVh7LYx9XY=","private":true,"main":"main.cjs","allowScripts":{"electron-winstaller@5.4.0":true}}
---
