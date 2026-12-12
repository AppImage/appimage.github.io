---
layout: app

permalink: /SynthAxis_Slicer/
description: "SynthAxis Slicer Beta - 3D printing slicer by SynthAxis Solutions."

icons:
  - SynthAxis_Slicer/icons/256x256/synthaxis-slicer-beta.png

screenshots:
  - SynthAxis_Slicer/screenshot.png

authors:

links:

desktop:
  Desktop Entry:
    Name: SynthAxis Slicer Beta
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: synthaxis-slicer-beta
    StartupWMClass: SynthAxis Slicer Beta
    X-AppImage-Version: 0.27.0-beta.109
    Comment: SynthAxis Slicer Beta - 3D printing slicer by SynthAxis Solutions.
    Categories: Graphics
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
    X-AppImage-Glibc-Required: GLIBC_2.35

electron: {"name":"synthaxis-slicer-beta","version":"0.27.0-beta.109","private":true,"description":"SynthAxis Slicer Beta - 3D printing slicer by SynthAxis Solutions.","author":{"name":"SynthAxis Solutions"},"homepage":"https://synthaxissolutions.com","main":"ap01-live-dev/packaged_entry.cjs","dependencies":{"@serialport/parser-readline":"^12.0.0","serialport":"^12.0.0"},"desktop":"electron .","license":"SEE LICENSE IN LICENSE.txt"}
---
