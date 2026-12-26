---
layout: app

permalink: /FSW_Launcher/
description: "Full Spectrum Warrior native port: install from your disc and play"
license: "MIT"

icons:
  - FSW_Launcher/icons/128x128/fsw-launcher.png

screenshots:
  - FSW_Launcher/screenshot.png

authors:
  - name: "FridiNaTor1"
    url: "https://github.com/FridiNaTor1"

links:
  - type: GitHub
    url: FridiNaTor1/FSWLauncher
  - type: Download
    url: https://github.com/FridiNaTor1/FSWLauncher/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: FSW Launcher
    Comment: 'Full Spectrum Warrior native port: install from your disc and play'
    Exec: fsw-launcher
    Icon: fsw-launcher
    Terminal: false
    Categories: Game
    StartupWMClass: fsw-launcher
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
    X-AppImage-Payload-License: MIT
---
