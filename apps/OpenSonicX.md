---
layout: app

permalink: /OpenSonicX/
description: "OpenSonicX as a desktop app: works offline and updates itself."
license: "MIT"

icons:
  - OpenSonicX/icons/1024x1024/opensonicx.png

screenshots:
  - OpenSonicX/screenshot.png

authors:
  - name: "fgbona"
    url: "https://github.com/fgbona"

links:
  - type: GitHub
    url: fgbona/OpenSonicX
  - type: Download
    url: https://github.com/fgbona/OpenSonicX/releases

desktop:
  Desktop Entry:
    Name: OpenSonicX
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: opensonicx
    StartupWMClass: OpenSonicX
    X-AppImage-Version: 2.2.1
    Comment: 'OpenSonicX as a desktop app: works offline and updates itself.'
    Categories: Audio
  AppImageHub:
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

electron: {"name":"@pocket-master/desktop","version":"2.2.1","private":true,"description":"OpenSonicX as a desktop app: works offline and updates itself.","author":"Fernando Bona","homepage":"https://github.com/fgbona/OpenSonicX#readme","license":"MIT","type":"module","main":"dist/main.cjs"}
---
