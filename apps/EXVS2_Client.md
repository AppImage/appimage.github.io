---
layout: app

permalink: /EXVS2_Client/
description: "Card server, web UI and stand-in LM for Extreme Vs. 2 Infinite Boost"
license: "GPL-3.0"

icons:
  - EXVS2_Client/icons/256x256/exvs2-client.png

screenshots:
  - EXVS2_Client/screenshot.png

authors:
  - name: "ServerOmega"
    url: "https://github.com/ServerOmega"

links:
  - type: GitHub
    url: ServerOmega/exvs2-client
  - type: Download
    url: https://github.com/ServerOmega/exvs2-client/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: EXVS2 Client
    Comment: Card server, web UI and stand-in LM for Extreme Vs. 2 Infinite Boost
    Exec: exvs2-client
    Icon: exvs2-client
    Terminal: false
    Categories: Game
    StartupNotify: true
    StartupWMClass: exvs2-client
    Keywords: EXVS2
    X-AppImage-Version: 0.1.0-pre.12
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
    X-AppImage-Glibc-Required: GLIBC_2.36
    X-AppImage-Payload-License: GPL-3.0
---
