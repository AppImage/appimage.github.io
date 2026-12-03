---
layout: app

permalink: /OpenMind_Harness/
description: "OpenMind Harness desktop shell for Windows and Linux"
license: "GPL-3.0"

icons:
  - OpenMind_Harness/icons/1024x1024/openmind-harness-desktop.png

screenshots:
  - OpenMind_Harness/screenshot.png

authors:
  - name: "tjcrims0nx"
    url: "https://github.com/tjcrims0nx"

links:
  - type: GitHub
    url: tjcrims0nx/openmind-harness
  - type: Download
    url: https://github.com/tjcrims0nx/openmind-harness/releases

desktop:
  Desktop Entry:
    Name: OpenMind Harness
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: openmind-harness-desktop
    StartupWMClass: OpenMind Harness
    X-AppImage-Version: 0.1.0
    Comment: OpenMind Harness desktop shell for Windows and Linux
    Categories: Development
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
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"openmind-harness-desktop","version":"0.1.0","private":true,"description":"OpenMind Harness desktop shell for Windows and Linux","main":"main.cjs","homepage":"https://github.com/tjcrims0nx/openmind-harness","author":{"name":"Cerberus AI","email":"tjcrims0n420@gmail.com"}}
---
