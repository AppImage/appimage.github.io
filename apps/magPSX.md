---
layout: app

permalink: /magPSX/
description: "PlayStation emulator"
license: "GPL-2.0"

icons:
  - magPSX/icons/256x256/armpsx.png

screenshots:
  - magPSX/screenshot.png

authors:
  - name: "Armulation"
    url: "https://github.com/Armulation"

links:
  - type: GitHub
    url: Armulation/magPSX
  - type: Download
    url: https://github.com/Armulation/magPSX/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: armPSX
    Comment: PlayStation emulator
    Exec: armpsx %f
    Icon: armpsx
    Terminal: false
    Categories: Game
    MimeType: application/x-cue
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
    X-AppImage-Glibc-Required: GLIBC_2.29
    X-AppImage-Payload-License: GPL-2.0
---
