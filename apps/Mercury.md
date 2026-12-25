---
layout: app

permalink: /Mercury/
description: "HF radio modem for ARQ and broadcast digital communication"
license: "GPL-3.0-or-later"

icons:
  - Mercury/icons/256x256/org.rhizomatica.mercury.png

screenshots:
  - Mercury/screenshot.png

authors:
  - name: "Rhizomatica"
    url: "https://github.com/Rhizomatica"

links:
  - type: GitHub
    url: Rhizomatica/mercury
  - type: Download
    url: https://github.com/Rhizomatica/mercury/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.0
    Name: Mercury Modem
    GenericName: HF Modem
    Comment: HF radio modem for ARQ and broadcast digital communication
    Exec: mercury-ui
    Icon: org.rhizomatica.mercury
    Terminal: false
    Categories: Network
    Keywords: HF
    StartupNotify: true
    X-AppImage-Version: 1.9.29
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
    X-AppImage-Glibc-Required: GLIBC_2.30
    X-AppImage-Payload-License: GPL-3.0
---
